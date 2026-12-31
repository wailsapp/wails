package com.wails.app;

import android.animation.ValueAnimator;
import android.app.Activity;
import android.app.UiModeManager;
import android.content.ClipData;
import android.content.ContentResolver;
import android.content.Context;
import android.content.res.Configuration;
import android.database.Cursor;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Rect;
import android.graphics.drawable.Drawable;
import android.net.Uri;
import android.opengl.GLSurfaceView;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.SystemClock;
import android.provider.OpenableColumns;
import android.text.Editable;
import android.text.InputFilter;
import android.text.InputType;
import android.text.Layout;
import android.text.Spannable;
import android.text.SpannableStringBuilder;
import android.text.Spanned;
import android.text.TextWatcher;
import android.text.format.DateFormat;
import android.text.style.LineHeightSpan;
import android.text.style.ReplacementSpan;
import android.util.Log;
import android.util.TypedValue;
import android.view.ActionMode;
import android.view.DragAndDropPermissions;
import android.view.DragEvent;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.Menu;
import android.view.MenuItem;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewConfiguration;
import android.view.ViewGroup;
import android.view.Window;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.view.accessibility.AccessibilityEvent;
import android.view.inputmethod.BaseInputConnection;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputConnection;
import android.view.inputmethod.InputConnectionWrapper;
import android.view.inputmethod.InputMethodManager;
import android.widget.EditText;
import android.widget.Magnifier;

import androidx.core.view.ViewCompat;
import androidx.core.view.accessibility.AccessibilityNodeInfoCompat;
import androidx.customview.widget.ExploreByTouchHelper;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.util.ArrayList;
import java.util.Calendar;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;

import javax.microedition.khronos.egl.EGL10;
import javax.microedition.khronos.egl.EGLConfig;
import javax.microedition.khronos.egl.EGLDisplay;
import javax.microedition.khronos.opengles.GL10;

/**
 * FluidUIView shows a window drawn by a GPU toolkit (application.NewFluidUIWindow)
 * instead of the WebView. The Go side draws with OpenGL ES on GLSurfaceView's
 * rendering thread, and asks for each frame: nothing is drawn while nothing
 * changes. A hidden EditText serves the input method while a text field of the
 * content has focus; the content draws the text itself.
 *
 * The view keeps its content clear of the system bars and display cutouts, and
 * the area it leaves takes the content's page colour.
 */
public class FluidUIView extends ViewGroup {
    private static native void nativeAttach(FluidUIView view);
    private static native void nativeSurfaceCreated();
    private static native void nativeSurfaceChanged(int width, int height, float density);
    private static native void nativeDensity(float density);
    private static native void nativeSaveGPUResources();
    private static native String nativeAccessibilityNodes();
    private static native String nativeAccessibilityNode(int id);
    private static native int nativeAccessibilityAt(float x, float y);
    private static native boolean nativeAccessibilityAction(int id, String action, String text, int start, int end, float value);
    private static native boolean nativeAcceptsFiles();
    private static native boolean nativeDropFiles(String paths, float x, float y);
    private static native void nativePreferences(boolean dark, int contrast, boolean reducedMotion, float fontScale,
            String locale, int firstWeekday, boolean hour24, boolean hasAccent, int accent);
    private static native void nativeDrawFrame();
    private static native void nativeTouch(int id, int phase, float x, float y);
    private static native void nativeKey(int keyCode, boolean down);
    private static native void nativePointer(float x, float y);
    private static native void nativeButton(int button, boolean down);
    private static native void nativeScroll(float dx, float dy);
    private static native void nativeVisible(boolean visible, boolean focused);
    private static native void nativeTextInputState(String text, int selectionStart, int selectionEnd, int composingStart, int composingEnd, boolean passthroughKey, long generation);
    private static native void nativeTextInputEnded();
    private static native void nativeEditReplace(long seq, long field, int start, int end, String text);
    private static native void nativeEditSelect(long seq, long field, int anchor, int caret);
    private static native void nativeEditMark(long seq, long field, int start, int end);
    private static native void nativeEditKey(long seq, int keyCode);
    private static native void nativeVirtualKeyboard(boolean shown, int x, int y, int width, int height);

    // Touch phases, as the Go side reads them.
    private static final int TOUCH_DOWN = 0, TOUCH_MOVED = 1, TOUCH_UP = 2;

    private final GLSurfaceView surface;
    private final GPUEditText editText;
    private final GPUTextField textField;
    private final GPUAccessibility accessibility;
    private final Handler mainHandler = new Handler(Looper.getMainLooper());

    private long textInputGeneration;
    private int caretX, caretY, caretWidth, caretHeight;
    // textInputActive is true from startTextInput until dismissTextInput or a
    // reported user ending.
    private boolean textInputActive;
    private boolean suppressTextInputReports;
    private boolean passthroughKeyPending;
    private boolean virtualKeyboardShown;
    // mouseButtons is the MotionEvent button state the content last heard.
    private int mouseButtons;

    public FluidUIView(Context context) {
        super(context);
        setFocusable(true);
        setFocusableInTouchMode(true);
        // The view takes the keyboard's focus between text fields. Android would
        // mark it with its default focus highlight, a translucent wash over the
        // whole content; the content shows its own focus.
        if (Build.VERSION.SDK_INT >= 26) {
            setDefaultFocusHighlightEnabled(false);
        }

        surface = new GLSurfaceView(context);
        surface.setEGLContextClientVersion(3);
        surface.setEGLConfigChooser(new ConfigChooser());
        surface.setPreserveEGLContextOnPause(true);
        surface.setRenderer(new Renderer());
        surface.setRenderMode(GLSurfaceView.RENDERMODE_WHEN_DIRTY);
        addView(surface);

        editText = new GPUEditText(context);
        addView(editText);

        textField = new GPUTextField(context);
        addView(textField);

        accessibility = new GPUAccessibility(this);
        ViewCompat.setAccessibilityDelegate(this, accessibility);

        setOnDragListener(this::onFileDrag);

        nativeAttach(this);
        reportPreferences();
        getViewTreeObserver().addOnGlobalLayoutListener(this::reportVirtualKeyboardState);
        requestFocus();
    }

    // MARK: Called by the Go side, on any thread

    public void requestFrame() {
        surface.requestRender();
    }

    // setPageColour colours what is around the content as its page: the view's
    // margins, and the system bars, whose icons it makes light or dark to show
    // on it. From Android 15 the bars are transparent, over the margins.
    public void setPageColour(final int argb) {
        mainHandler.post(() -> {
            setBackgroundColor(argb);
            if (!(getContext() instanceof Activity)) {
                return;
            }
            Window window = ((Activity) getContext()).getWindow();
            window.setStatusBarColor(argb);
            window.setNavigationBarColor(argb);
            boolean light = isLight(argb);
            if (Build.VERSION.SDK_INT >= 30) {
                WindowInsetsController controller = window.getInsetsController();
                if (controller != null) {
                    int bars = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
                    controller.setSystemBarsAppearance(light ? bars : 0, bars);
                }
            } else if (Build.VERSION.SDK_INT >= 23) {
                View decor = window.getDecorView();
                int flags = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
                if (Build.VERSION.SDK_INT >= 26) {
                    flags |= View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
                }
                int visibility = decor.getSystemUiVisibility();
                decor.setSystemUiVisibility(light ? visibility | flags : visibility & ~flags);
            }
        });
    }

    // isLight reports whether dark icons read better than light ones on argb.
    static boolean isLight(int argb) {
        double r = ((argb >> 16) & 0xff) / 255.0, g = ((argb >> 8) & 0xff) / 255.0, b = (argb & 0xff) / 255.0;
        return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.5;
    }

    // startTextInput seeds the edit text with the field's text and selection, in
    // UTF-16 units, places it at the caret, in the surface's pixels, and shows
    // the software keyboard.
    public void startTextInput(final String text, final long selectionStart, final long selectionEnd, final long x, final long y, final long width, final long height, final long generation) {
        mainHandler.post(() -> {
            textInputActive = true;
            textInputGeneration = generation;
            caretX = (int) x;
            caretY = (int) y;
            caretWidth = (int) width;
            caretHeight = (int) height;
            layoutEditText();
            // Seeding is not the person's input, so it is not reported.
            suppressTextInputReports = true;
            editText.setText(text);
            int length = editText.getText().length();
            editText.setSelection(clamp((int) selectionStart, length), clamp((int) selectionEnd, length));
            suppressTextInputReports = false;
            editText.requestFocus();
            showSoftInput();
        });
    }

    // moveTextInput moves the edit text to the caret of a session that goes on
    // with the edit text's own text: its text, selection and the input method's
    // state stay as they are.
    public void moveTextInput(final int x, final int y, final int width, final int height) {
        mainHandler.post(() -> {
            caretX = x;
            caretY = y;
            caretWidth = width;
            caretHeight = height;
            layoutEditText();
        });
    }

    // setEditor shows Android's text field over the content's focused one, or takes it
    // away when there is none to edit.
    public void setEditor(final String field) {
        mainHandler.post(() -> textField.show(field));
    }

    // accessibilityChanged is the content's tree changing: the screen reader
    // reads it again, and moves with the content's focus when that moved.
    public void accessibilityChanged(final boolean moved, final int focused) {
        mainHandler.post(() -> {
            accessibility.invalidateRoot();
            if (moved && focused != 0) {
                accessibility.sendEventForVirtualView(focused, AccessibilityEvent.TYPE_VIEW_FOCUSED);
            }
        });
    }

    public void announce(final String text, final boolean assertive) {
        mainHandler.post(() -> announceForAccessibility(text));
    }

    public void dismissTextInput() {
        mainHandler.post(() -> {
            // Ending first keeps the keyboard hiding from counting as the
            // person dismissing it.
            textInputActive = false;
            suppressTextInputReports = true;
            editText.setText("");
            suppressTextInputReports = false;
            // The text field has the keyboard, and keeps it.
            if (textField.isShowing()) {
                return;
            }
            hideSoftInput();
            editText.clearFocus();
            requestFocus();
        });
    }

    // MARK: Called by MainActivity

    public void onResume() {
        // Settings that are no configuration, such as animation scales, change
        // while the application is away.
        reportPreferences();
        surface.onResume();
        nativeVisible(true, hasWindowFocus());
    }

    public void onPause() {
        nativeVisible(false, false);
        // What the window has on the GPU is saved while its context is current,
        // for a context that replaces it: one Android makes after taking this
        // one, or a new activity's. Resuming in this context discards the copy.
        surface.queueEvent(FluidUIView::nativeSaveGPUResources);
        surface.onPause();
    }

    // The display's density can change without the surface's size, such as when
    // the person changes the display size setting.
    @Override
    protected void onConfigurationChanged(Configuration config) {
        super.onConfigurationChanged(config);
        nativeDensity(getResources().getDisplayMetrics().density);
        reportPreferences();
    }

    // reportPreferences tells the content the settings it follows: dark mode,
    // contrast, animations, font size, language and region.
    private void reportPreferences() {
        Context context = getContext();
        Configuration config = getResources().getConfiguration();
        boolean dark = (config.uiMode & Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES;
        // -1 for unknown, else whether the person asked for more contrast.
        int contrast = -1;
        if (Build.VERSION.SDK_INT >= 34) {
            UiModeManager modes = (UiModeManager) context.getSystemService(Context.UI_MODE_SERVICE);
            if (modes != null) {
                contrast = modes.getContrast() > 0 ? 1 : 0;
            }
        }
        boolean reducedMotion = Build.VERSION.SDK_INT >= 26 && !ValueAnimator.areAnimatorsEnabled();
        Locale locale = Build.VERSION.SDK_INT >= 24 ? config.getLocales().get(0) : config.locale;
        int firstWeekday = Calendar.getInstance(locale).getFirstDayOfWeek() - Calendar.SUNDAY;
        boolean hasAccent = Build.VERSION.SDK_INT >= 31;
        int accent = hasAccent ? context.getColor(android.R.color.system_accent1_600) : 0;
        nativePreferences(dark, contrast, reducedMotion, config.fontScale, locale.toLanguageTag(), firstWeekday,
                DateFormat.is24HourFormat(context), hasAccent, accent);
    }

    // MARK: Layout

    @Override
    protected void onLayout(boolean changed, int left, int top, int right, int bottom) {
        surface.layout(getPaddingLeft(), getPaddingTop(), right - left - getPaddingRight(), bottom - top - getPaddingBottom());
        layoutEditText();
        textField.place();
    }

    @Override
    public WindowInsets onApplyWindowInsets(WindowInsets insets) {
        int left, top, right, bottom;
        if (Build.VERSION.SDK_INT >= 30) {
            android.graphics.Insets bars = insets.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
            left = bars.left;
            top = bars.top;
            right = bars.right;
            bottom = bars.bottom;
        } else {
            left = insets.getSystemWindowInsetLeft();
            top = insets.getSystemWindowInsetTop();
            right = insets.getSystemWindowInsetRight();
            bottom = insets.getSystemWindowInsetBottom();
        }
        setPadding(left, top, right, bottom);
        // With an edge-to-edge window, the software keyboard changes the insets
        // without a layout, so the global layout listener does not hear it.
        reportVirtualKeyboardState();
        return insets;
    }

    // layoutEditText puts the edit text at the content's caret, so the input
    // method anchors its candidates there. It is transparent and takes no touches.
    private void layoutEditText() {
        int x = getPaddingLeft() + caretX;
        int y = getPaddingTop() + caretY;
        editText.layout(x, y, x + Math.max(caretWidth, 1), y + Math.max(caretHeight, 1));
    }

    @Override
    public void onWindowFocusChanged(boolean hasWindowFocus) {
        super.onWindowFocusChanged(hasWindowFocus);
        nativeVisible(true, hasWindowFocus);
        if (!hasWindowFocus) {
            // The keyboard hiding with the focus is not the person dismissing it.
            virtualKeyboardShown = false;
            return;
        }
        // Text input outlives a focus loss, and a show without focus was ignored.
        if (textInputActive) {
            showSoftInput();
        }
    }

    // MARK: Dropped files

    // onFileDrag takes files another application drags in, such as from the
    // other side of a split screen. Each is copied into a folder of the drop's
    // own in the cache, off the main thread, and the content is given the
    // copies' paths on the main thread.
    private boolean onFileDrag(View view, DragEvent event) {
        switch (event.getAction()) {
            case DragEvent.ACTION_DRAG_STARTED:
                return nativeAcceptsFiles() && event.getClipDescription() != null && event.getClipDescription().getMimeTypeCount() > 0;
            case DragEvent.ACTION_DROP:
                ClipData clip = event.getClipData();
                if (clip == null || Build.VERSION.SDK_INT < 24 || !(getContext() instanceof Activity)) {
                    return false;
                }
                final DragAndDropPermissions permissions = ((Activity) getContext()).requestDragAndDropPermissions(event);
                final float x = event.getX() - surface.getLeft(), y = event.getY() - surface.getTop();
                final List<Uri> uris = new ArrayList<>();
                for (int i = 0; i < clip.getItemCount(); i++) {
                    Uri uri = clip.getItemAt(i).getUri();
                    if (uri != null) {
                        uris.add(uri);
                    }
                }
                new Thread(() -> {
                    String paths = copyDroppedFiles(uris);
                    if (permissions != null) {
                        permissions.release();
                    }
                    if (!paths.isEmpty()) {
                        mainHandler.post(() -> nativeDropFiles(paths, x, y));
                    }
                }, "wails-drop").start();
                return true;
        }
        return true;
    }

    // copyDroppedFiles copies each content URI into the cache, and returns the
    // copies' paths, separated by NULs.
    private String copyDroppedFiles(List<Uri> uris) {
        File folder = new File(getContext().getCacheDir(), "wails-drops/" + java.util.UUID.randomUUID());
        if (!folder.mkdirs()) {
            return "";
        }
        StringBuilder paths = new StringBuilder();
        ContentResolver resolver = getContext().getContentResolver();
        for (int i = 0; i < uris.size(); i++) {
            Uri uri = uris.get(i);
            String name = uri.getLastPathSegment();
            try (Cursor cursor = resolver.query(uri, new String[]{OpenableColumns.DISPLAY_NAME}, null, null, null)) {
                if (cursor != null && cursor.moveToFirst() && !cursor.isNull(0)) {
                    name = cursor.getString(0);
                }
            } catch (Exception ignored) {
                // The name is only a nicety.
            }
            if (name == null || name.isEmpty()) {
                name = "file";
            }
            File file = new File(folder, i + "-" + name.replace('/', '_'));
            try (InputStream in = resolver.openInputStream(uri); OutputStream out = new FileOutputStream(file)) {
                if (in == null) {
                    continue;
                }
                byte[] buffer = new byte[64 * 1024];
                for (int n; (n = in.read(buffer)) > 0; ) {
                    out.write(buffer, 0, n);
                }
            } catch (IOException e) {
                Log.e("FluidUIView", "dropped file", e);
                continue;
            }
            if (paths.length() > 0) {
                paths.append('\0');
            }
            paths.append(file.getAbsolutePath());
        }
        return paths.toString();
    }

    // MARK: Screen reader

    // Exploring by touch arrives as hover events.
    @Override
    public boolean dispatchHoverEvent(MotionEvent e) {
        return accessibility.dispatchHoverEvent(e) || super.dispatchHoverEvent(e);
    }

    @Override
    protected void onFocusChanged(boolean gainFocus, int direction, Rect previouslyFocusedRect) {
        super.onFocusChanged(gainFocus, direction, previouslyFocusedRect);
        accessibility.onFocusChanged(gainFocus, direction, previouslyFocusedRect);
    }

    // GPUAccessibility gives TalkBack the content's semantic tree as virtual
    // views of this one: the nodes Go reads to it, in reading order, with their
    // roles, states and actions, placed where the content draws them.
    private class GPUAccessibility extends ExploreByTouchHelper {
        GPUAccessibility(View host) {
            super(host);
        }

        @Override
        protected int getVirtualViewAt(float x, float y) {
            int id = nativeAccessibilityAt(x - surface.getLeft(), y - surface.getTop());
            return id == 0 ? INVALID_ID : id;
        }

        @Override
        protected void getVisibleVirtualViews(List<Integer> ids) {
            try {
                JSONArray nodes = new JSONArray(nativeAccessibilityNodes());
                for (int i = 0; i < nodes.length(); i++) {
                    ids.add(nodes.getJSONObject(i).getInt("id"));
                }
            } catch (JSONException e) {
                Log.e("FluidUIView", "accessibility tree", e);
            }
        }

        @Override
        protected void onPopulateNodeForVirtualView(int id, AccessibilityNodeInfoCompat info) {
            JSONObject node = null;
            try {
                String encoded = nativeAccessibilityNode(id);
                if (!encoded.isEmpty()) {
                    node = new JSONObject(encoded);
                }
            } catch (JSONException e) {
                Log.e("FluidUIView", "accessibility node", e);
            }
            if (node == null) {
                // Gone since the screen reader listed it.
                info.setContentDescription("");
                info.setBoundsInParent(new Rect(0, 0, 1, 1));
                return;
            }
            populate(node, info);
        }

        @Override
        protected boolean onPerformActionForVirtualView(int id, int action, Bundle arguments) {
            String name = null, text = "";
            int start = 0, end = 0;
            float value = 0;
            switch (action) {
                case AccessibilityNodeInfoCompat.ACTION_CLICK:
                    name = "activate";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_FOCUS:
                    name = "focus";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_SCROLL_FORWARD:
                    name = "scrollForward";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_SCROLL_BACKWARD:
                    name = "scrollBackward";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_EXPAND:
                    name = "expand";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_COLLAPSE:
                    name = "collapse";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_SELECT:
                    name = "select";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_CLEAR_SELECTION:
                    name = "deselect";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_COPY:
                    name = "copy";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_CUT:
                    name = "cut";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_PASTE:
                    name = "paste";
                    break;
                case AccessibilityNodeInfoCompat.ACTION_SET_TEXT:
                    name = "setText";
                    CharSequence chars = arguments == null ? null : arguments.getCharSequence(AccessibilityNodeInfoCompat.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE);
                    text = chars == null ? "" : chars.toString();
                    break;
                case AccessibilityNodeInfoCompat.ACTION_SET_SELECTION:
                    name = "setSelection";
                    if (arguments != null) {
                        start = arguments.getInt(AccessibilityNodeInfoCompat.ACTION_ARGUMENT_SELECTION_START_INT, 0);
                        end = arguments.getInt(AccessibilityNodeInfoCompat.ACTION_ARGUMENT_SELECTION_END_INT, start);
                    }
                    break;
                default:
                    if (action == android.R.id.accessibilityActionShowOnScreen) {
                        name = "showOnScreen";
                    } else if (Build.VERSION.SDK_INT >= 24 && action == android.R.id.accessibilityActionSetProgress) {
                        name = "setValue";
                        value = arguments == null ? 0 : arguments.getFloat(AccessibilityNodeInfoCompat.ACTION_ARGUMENT_PROGRESS_VALUE, 0);
                    }
            }
            return name != null && nativeAccessibilityAction(id, name, text, start, end, value);
        }

        private void populate(JSONObject node, AccessibilityNodeInfoCompat info) {
            String role = node.optString("role");
            String name = node.optString("name");
            String value = node.optString("value");
            String description = node.optString("description");
            boolean editable = node.optBoolean("editable");
            boolean adjustable = node.optBoolean("adjustable");
            boolean scrollable = node.optBoolean("scrollable");
            info.setClassName(className(role, editable, adjustable, scrollable));

            float density = getResources().getDisplayMetrics().density;
            int left = surface.getLeft() + Math.round((float) node.optDouble("x") * density);
            int top = surface.getTop() + Math.round((float) node.optDouble("y") * density);
            int width = Math.max(1, Math.round((float) node.optDouble("w") * density));
            int height = Math.max(1, Math.round((float) node.optDouble("h") * density));
            info.setBoundsInParent(new Rect(left, top, left + width, top + height));
            info.setVisibleToUser(node.optBoolean("visible"));

            if (editable) {
                // The field's label, or its placeholder while it has none.
                String placeholder = node.optString("placeholder");
                info.setText(value);
                info.setHintText(name.isEmpty() ? placeholder : name);
                info.setEditable(true);
                info.setMultiLine(node.optBoolean("multiline"));
                info.setPassword(node.optBoolean("password"));
                info.setTextSelection(node.optInt("textStart"), node.optInt("textEnd"));
            } else if ("text".equals(role) || "heading".equals(role) || "status".equals(role)) {
                info.setText(name.isEmpty() ? value : name);
            } else {
                info.setContentDescription(name);
                if (!value.isEmpty() && Build.VERSION.SDK_INT >= 30) {
                    info.setStateDescription(value);
                }
            }
            if (!description.isEmpty()) {
                info.setTooltipText(description);
            }
            String checked = node.optString("checked");
            if (!checked.isEmpty()) {
                info.setCheckable(true);
                info.setChecked("true".equals(checked));
            }
            info.setSelected(node.optBoolean("selected"));
            info.setEnabled(!node.optBoolean("disabled"));
            // TalkBack says "heading", and its heading navigation stops here.
            info.setHeading("heading".equals(role));
            info.setFocused(node.optBoolean("focused"));
            info.setScrollable(scrollable);
            if (node.has("range")) {
                JSONObject range = node.optJSONObject("range");
                info.setRangeInfo(AccessibilityNodeInfoCompat.RangeInfoCompat.obtain(
                        AccessibilityNodeInfoCompat.RangeInfoCompat.RANGE_TYPE_FLOAT,
                        (float) range.optDouble("Min"), (float) range.optDouble("Max"), (float) range.optDouble("Value")));
            }

            JSONArray actions = node.optJSONArray("actions");
            boolean focusable = false, clickable = node.optBoolean("clickable");
            for (int i = 0; actions != null && i < actions.length(); i++) {
                switch (actions.optString(i)) {
                    case "focus":
                        focusable = true;
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_FOCUS);
                        break;
                    case "setText":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_SET_TEXT);
                        break;
                    case "setSelection":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_SET_SELECTION);
                        break;
                    case "expand":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_EXPAND);
                        break;
                    case "collapse":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_COLLAPSE);
                        break;
                    case "select":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_SELECT);
                        break;
                    case "deselect":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_CLEAR_SELECTION);
                        break;
                    case "copy":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_COPY);
                        break;
                    case "cut":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_CUT);
                        break;
                    case "paste":
                        info.addAction(AccessibilityNodeInfoCompat.ACTION_PASTE);
                        break;
                    case "showOnScreen":
                        info.addAction(AccessibilityNodeInfoCompat.AccessibilityActionCompat.ACTION_SHOW_ON_SCREEN);
                        break;
                    case "setValue":
                        if (Build.VERSION.SDK_INT >= 24) {
                            info.addAction(AccessibilityNodeInfoCompat.AccessibilityActionCompat.ACTION_SET_PROGRESS);
                        }
                        break;
                }
            }
            // A field is activated to edit it.
            if (clickable || editable && focusable) {
                info.setClickable(true);
                info.addAction(AccessibilityNodeInfoCompat.ACTION_CLICK);
            }
            info.setFocusable(focusable || clickable);
            if (scrollable || adjustable) {
                info.addAction(AccessibilityNodeInfoCompat.ACTION_SCROLL_FORWARD);
                info.addAction(AccessibilityNodeInfoCompat.ACTION_SCROLL_BACKWARD);
            }
        }

        // className tells TalkBack what kind of control a node is, as the Android
        // widget it would be.
        private String className(String role, boolean editable, boolean adjustable, boolean scrollable) {
            if (editable) {
                return "android.widget.EditText";
            }
            switch (role) {
                case "button":
                case "menu-item":
                case "menu-bar-item":
                case "option":
                case "tab":
                    return "android.widget.Button";
                case "checkbox":
                case "menu-item-checkbox":
                    return "android.widget.CheckBox";
                case "switch":
                    return "android.widget.Switch";
                case "radio":
                case "menu-item-radio":
                    return "android.widget.RadioButton";
                case "slider":
                case "spin-button":
                    return adjustable ? "android.widget.SeekBar" : "android.widget.ProgressBar";
                case "progress":
                    return "android.widget.ProgressBar";
                case "image":
                    return "android.widget.ImageView";
                case "combo-box":
                    return "android.widget.Spinner";
                case "text":
                case "heading":
                case "status":
                case "link":
                    return "android.widget.TextView";
            }
            return scrollable ? "android.widget.ScrollView" : "android.view.View";
        }
    }

    // MARK: Input

    // A mouse or a trackpad moves the content's pointer and presses its buttons,
    // rather than touching: it hovers, and it has more than one button.
    private static boolean isMouse(MotionEvent e) {
        return e.getToolType(0) == MotionEvent.TOOL_TYPE_MOUSE;
    }

    private void reportMouse(MotionEvent e) {
        nativePointer(e.getX() - surface.getLeft(), e.getY() - surface.getTop());
        int buttons = e.getButtonState();
        if (e.getActionMasked() == MotionEvent.ACTION_CANCEL) {
            buttons = 0;
        }
        // Ebitengine's buttons: left 0, middle 1, right 2, back 3, forward 4.
        int[][] map = {
            {MotionEvent.BUTTON_PRIMARY, 0}, {MotionEvent.BUTTON_TERTIARY, 1}, {MotionEvent.BUTTON_SECONDARY, 2},
            {MotionEvent.BUTTON_BACK, 3}, {MotionEvent.BUTTON_FORWARD, 4},
        };
        for (int[] m : map) {
            boolean was = (mouseButtons & m[0]) != 0, is = (buttons & m[0]) != 0;
            if (was != is) {
                nativeButton(m[1], is);
            }
        }
        mouseButtons = buttons;
    }

    // Hover and the wheel arrive as generic motion.
    @Override
    public boolean onGenericMotionEvent(MotionEvent e) {
        switch (e.getActionMasked()) {
            case MotionEvent.ACTION_HOVER_ENTER:
            case MotionEvent.ACTION_HOVER_MOVE:
                nativePointer(e.getX() - surface.getLeft(), e.getY() - surface.getTop());
                return true;
            case MotionEvent.ACTION_SCROLL:
                nativeScroll(e.getAxisValue(MotionEvent.AXIS_HSCROLL), e.getAxisValue(MotionEvent.AXIS_VSCROLL));
                return true;
        }
        return super.onGenericMotionEvent(e);
    }

    @Override
    public boolean onTouchEvent(MotionEvent e) {
        if (isMouse(e)) {
            reportMouse(e);
            return true;
        }
        // The action index is only valid for the pointer it names; the others moved.
        int actionIndex = e.getActionIndex();
        int masked = e.getActionMasked();
        float dx = surface.getLeft(), dy = surface.getTop();
        for (int i = 0; i < e.getPointerCount(); i++) {
            int phase = TOUCH_MOVED;
            if (i == actionIndex) {
                switch (masked) {
                    case MotionEvent.ACTION_DOWN:
                    case MotionEvent.ACTION_POINTER_DOWN:
                        phase = TOUCH_DOWN;
                        break;
                    case MotionEvent.ACTION_UP:
                    case MotionEvent.ACTION_POINTER_UP:
                        phase = TOUCH_UP;
                        break;
                }
            }
            if (masked == MotionEvent.ACTION_CANCEL) {
                phase = TOUCH_UP;
            }
            nativeTouch(e.getPointerId(i), phase, e.getX(i) - dx, e.getY(i) - dy);
        }
        return true;
    }

    @Override
    public boolean onKeyDown(int keyCode, KeyEvent event) {
        if (event.getRepeatCount() == 0) {
            nativeKey(keyCode, true);
        }
        return isContentKey(keyCode) || super.onKeyDown(keyCode, event);
    }

    @Override
    public boolean onKeyUp(int keyCode, KeyEvent event) {
        nativeKey(keyCode, false);
        return isContentKey(keyCode) || super.onKeyUp(keyCode, event);
    }

    // Back and volume keys stay the system's.
    private static boolean isContentKey(int keyCode) {
        switch (keyCode) {
            case KeyEvent.KEYCODE_BACK:
            case KeyEvent.KEYCODE_VOLUME_UP:
            case KeyEvent.KEYCODE_VOLUME_DOWN:
            case KeyEvent.KEYCODE_VOLUME_MUTE:
            case KeyEvent.KEYCODE_POWER:
                return false;
        }
        return true;
    }

    // MARK: Text input

    private void showSoftInput() {
        if (!hasWindowFocus()) {
            return;
        }
        InputMethodManager imm = (InputMethodManager) getContext().getSystemService(Context.INPUT_METHOD_SERVICE);
        imm.showSoftInput(editText, 0);
    }

    private void hideSoftInput() {
        InputMethodManager imm = (InputMethodManager) getContext().getSystemService(Context.INPUT_METHOD_SERVICE);
        imm.hideSoftInputFromWindow(getWindowToken(), 0);
    }

    private void reportTextInputState() {
        // The edit text reports its selection while it is being made.
        if (editText == null || suppressTextInputReports) {
            return;
        }
        Editable e = editText.getText();
        nativeTextInputState(e.toString(), editText.getSelectionStart(), editText.getSelectionEnd(),
                BaseInputConnection.getComposingSpanStart(e), BaseInputConnection.getComposingSpanEnd(e),
                passthroughKeyPending, textInputGeneration);
    }

    // reportTextInputEndedByUser reports the person ending text input, once: one
    // dismissal can arrive as a Back key and as the keyboard going.
    private void reportTextInputEndedByUser() {
        if (!textInputActive) {
            return;
        }
        textInputActive = false;
        nativeTextInputEnded();
    }

    // reportVirtualKeyboardState reports what the software keyboard leaves visible
    // of the surface, in its pixels, so the content can keep the caret above it.
    private void reportVirtualKeyboardState() {
        Rect frame = new Rect();
        getWindowVisibleDisplayFrame(frame);
        int[] location = new int[2];
        surface.getLocationOnScreen(location);
        int width = surface.getWidth(), height = surface.getHeight();
        int x0 = clamp(frame.left - location[0], width);
        int y0 = clamp(frame.top - location[1], height);
        int x1 = Math.max(clamp(frame.right - location[0], width), x0);
        int y1 = Math.max(clamp(frame.bottom - location[1], height), y0);
        boolean shown;
        if (Build.VERSION.SDK_INT >= 30) {
            WindowInsets insets = getRootWindowInsets();
            shown = insets != null && insets.isVisible(WindowInsets.Type.ime());
            if (shown) {
                // Some soft input modes leave the visible frame alone: clip by the
                // keyboard's inset, measured from the bottom of the window.
                android.graphics.Insets ime = insets.getInsets(WindowInsets.Type.ime());
                View root = getRootView();
                int[] rootLocation = new int[2];
                root.getLocationOnScreen(rootLocation);
                int imeTop = rootLocation[1] + root.getHeight() - ime.bottom - location[1];
                y1 = Math.min(Math.max(imeTop, y0), y1);
            }
        } else {
            View root = getRootView();
            int[] rootLocation = new int[2];
            root.getLocationOnScreen(rootLocation);
            shown = rootLocation[1] + root.getHeight() - frame.bottom > 100 * getResources().getDisplayMetrics().density;
        }
        boolean wasShown = virtualKeyboardShown;
        virtualKeyboardShown = shown;
        nativeVirtualKeyboard(shown, x0, y0, x1 - x0, y1 - y0);
        // The keyboard going while text input is active is the person dismissing
        // it, such as with a back gesture the input method takes by itself.
        if (wasShown && !shown && hasWindowFocus()) {
            reportTextInputEndedByUser();
        }
    }

    private static int clamp(int v, int max) {
        return Math.min(Math.max(v, 0), max);
    }

    // GPUEditText is the hidden edit text serving the input method. The Go side
    // seeds and reads its content; the content draws the text.
    private class GPUEditText extends EditText {
        // pressedKeyCodes holds the keys whose press the content has seen and
        // whose release it has not.
        private final Set<Integer> pressedKeyCodes = new HashSet<>();

        GPUEditText(Context context) {
            super(context);
            setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_MULTI_LINE);
            setImeOptions(EditorInfo.IME_FLAG_NO_EXTRACT_UI | EditorInfo.IME_FLAG_NO_FULLSCREEN);
            setFocusableInTouchMode(true);
            // An invisible or offscreen view cannot keep the focus or anchor the
            // input method, so this one is transparent instead.
            setAlpha(0.0f);
            setBackground(null);
            if (Build.VERSION.SDK_INT >= 26) {
                setDefaultFocusHighlightEnabled(false);
            }
            if (Build.VERSION.SDK_INT >= 26) {
                setImportantForAutofill(IMPORTANT_FOR_AUTOFILL_NO);
            }
            addTextChangedListener(new TextWatcher() {
                @Override
                public void beforeTextChanged(CharSequence s, int start, int count, int after) {
                }

                @Override
                public void onTextChanged(CharSequence s, int start, int before, int count) {
                }

                @Override
                public void afterTextChanged(Editable s) {
                    reportTextInputState();
                }
            });
        }

        @Override
        protected void onSelectionChanged(int selStart, int selEnd) {
            super.onSelectionChanged(selStart, selEnd);
            reportTextInputState();
        }

        // Composition changes can touch only the composing spans, which neither
        // the TextWatcher nor onSelectionChanged hears.
        @Override
        public InputConnection onCreateInputConnection(EditorInfo outAttrs) {
            InputConnection connection = super.onCreateInputConnection(outAttrs);
            if (connection == null) {
                return null;
            }
            return new InputConnectionWrapper(connection, false) {
                // An input method commits Return as a line break after the text it
                // finishes. The content decides what Return does, so only the text
                // is committed, and the key is reported.
                @Override
                public boolean commitText(CharSequence text, int newCursorPosition) {
                    if (text != null && text.length() > 0 && text.charAt(text.length() - 1) == '\n') {
                        passthroughKeyPending = true;
                        boolean result;
                        try {
                            result = super.commitText(text.subSequence(0, text.length() - 1), newCursorPosition);
                        } finally {
                            passthroughKeyPending = false;
                        }
                        nativeKey(KeyEvent.KEYCODE_ENTER, true);
                        nativeKey(KeyEvent.KEYCODE_ENTER, false);
                        return result;
                    }
                    return super.commitText(text, newCursorPosition);
                }

                @Override
                public boolean finishComposingText() {
                    boolean result = super.finishComposingText();
                    reportTextInputState();
                    return result;
                }

                @Override
                public boolean setComposingRegion(int start, int end) {
                    boolean result = super.setComposingRegion(start, end);
                    reportTextInputState();
                    return result;
                }

                @Override
                public boolean endBatchEdit() {
                    boolean result = super.endBatchEdit();
                    if (!result) {
                        reportTextInputState();
                    }
                    return result;
                }
            };
        }

        // The content takes the touches at the caret.
        @Override
        public boolean onTouchEvent(MotionEvent event) {
            return false;
        }

        // Back while the keyboard shows is the person dismissing it. Releases are
        // reported here too: an input method can consume the release of a key
        // whose press it delivered, which would leave the key held.
        @Override
        public boolean onKeyPreIme(int keyCode, KeyEvent event) {
            if (keyCode == KeyEvent.KEYCODE_BACK && event.getAction() == KeyEvent.ACTION_UP && virtualKeyboardShown) {
                reportTextInputEndedByUser();
            }
            if (event.getAction() == KeyEvent.ACTION_UP && pressedKeyCodes.remove(keyCode)) {
                nativeKey(keyCode, false);
            }
            return super.onKeyPreIme(keyCode, event);
        }

        // Keys reach the focused edit text instead of the view. Return is the
        // content's to act on, so it never becomes a line break here as well.
        @Override
        public boolean onKeyDown(int keyCode, KeyEvent event) {
            if (event.getRepeatCount() == 0 && isContentKey(keyCode)) {
                pressedKeyCodes.add(keyCode);
                nativeKey(keyCode, true);
            }
            if (keyCode == KeyEvent.KEYCODE_ENTER || keyCode == KeyEvent.KEYCODE_NUMPAD_ENTER) {
                return true;
            }
            return super.onKeyDown(keyCode, event);
        }

        @Override
        public boolean onKeyUp(int keyCode, KeyEvent event) {
            if (pressedKeyCodes.remove(keyCode)) {
                nativeKey(keyCode, false);
            }
            if (keyCode == KeyEvent.KEYCODE_ENTER || keyCode == KeyEvent.KEYCODE_NUMPAD_ENTER) {
                return true;
            }
            return super.onKeyUp(keyCode, event);
        }
    }

    // MARK: The text field

    // GPUTextField is Android's own text field over the content's focused one. The
    // content draws the text, and this shows none of it. It is laid out exactly as the
    // content's field is, each character as wide and each row broken where the content
    // has it, so that Android's caret, selection, handles, toolbar and keyboard are
    // where the text is. The person edits this copy of the text, and what changes is
    // reported, numbered, to the content, which answers with how it then has the field.
    private class GPUTextField extends EditText {
        // How far a vertical drag goes, in dp, before it scrolls what the field is in.
        private static final int SCROLL_SLOP = 10;
        // How long the magnifier stays after the selection last moved.
        private static final int MAGNIFIER_MILLIS = 900;
        // How long after a key or an input method's edit a selection change is theirs.
        private static final int TYPED_MILLIS = 250;

        private JSONObject field;
        private long id;
        private long sent;
        private boolean showing, multiline, password, readOnly, quiet;
        private int markStart, markEnd;
        private int fixedX, fixedY;
        private final Rows rows = new Rows();
        private final Set<Integer> pressed = new HashSet<>();
        private boolean respaced;

        private float downX, downY;
        private long downAt, typedAt;
        private boolean scrolling;
        private int lastStart, lastEnd, caretMoves;
        private long caretMovedAt;
        private Object magnifier;
        private final Runnable dismissMagnifier = this::dismissMagnifier;

        GPUTextField(Context context) {
            super(context);
            setVisibility(GONE);
            setBackground(null);
            setPadding(0, 0, 0, 0);
            setIncludeFontPadding(false);
            setGravity(Gravity.TOP | Gravity.START);
            setTextColor(Color.TRANSPARENT);
            setHintTextColor(Color.TRANSPARENT);
            setVerticalScrollBarEnabled(false);
            setHorizontalScrollBarEnabled(false);
            setOverScrollMode(OVER_SCROLL_NEVER);
            setFocusableInTouchMode(true);
            setImeOptions(EditorInfo.IME_FLAG_NO_EXTRACT_UI | EditorInfo.IME_FLAG_NO_FULLSCREEN);
            // The screen reader reads the content's own field.
            setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS);
            if (Build.VERSION.SDK_INT >= 23) {
                setBreakStrategy(Layout.BREAK_STRATEGY_SIMPLE);
                setHyphenationFrequency(Layout.HYPHENATION_FREQUENCY_NONE);
            }
            if (Build.VERSION.SDK_INT >= 26) {
                setDefaultFocusHighlightEnabled(false);
                setImportantForAutofill(IMPORTANT_FOR_AUTOFILL_NO);
            }
            // A text field's magnifier enlarges the view, where there is no text to see:
            // the content is on a surface of its own. Android leaves it out for a view
            // that is turned, by however little, and magnify shows one of the surface.
            setRotation(0.0001f);
            ActionMode.Callback menu = new MenuFilter();
            setCustomSelectionActionModeCallback(menu);
            if (Build.VERSION.SDK_INT >= 23) {
                setCustomInsertionActionModeCallback(menu);
            }
            colour();
            setFilters(new InputFilter[] {(source, start, end, dest, from, to) ->
                readOnly && !quiet ? dest.subSequence(from, to) : null});
            addTextChangedListener(new TextWatcher() {
                @Override
                public void beforeTextChanged(CharSequence s, int start, int count, int after) {
                }

                @Override
                public void onTextChanged(CharSequence s, int start, int before, int count) {
                    if (!quiet && showing) {
                        typedAt = SystemClock.uptimeMillis();
                        nativeEditReplace(++sent, id, start, start + before, s.subSequence(start, start + count).toString());
                    }
                }

                @Override
                public void afterTextChanged(Editable s) {
                    reportMark();
                }
            });
        }

        boolean isShowing() {
            return showing;
        }

        // colour makes the caret, the handles and the selection the system's accent, as
        // the system's own applications have them, where it has one.
        private void colour() {
            if (Build.VERSION.SDK_INT < 31) {
                return;
            }
            int accent = getContext().getColor(android.R.color.system_accent1_600);
            setHighlightColor(accent & 0xffffff | 0x59000000);
            setTextCursorDrawable(tinted(getTextCursorDrawable(), accent));
            setTextSelectHandle(tinted(getTextSelectHandle(), accent));
            setTextSelectHandleLeft(tinted(getTextSelectHandleLeft(), accent));
            setTextSelectHandleRight(tinted(getTextSelectHandleRight(), accent));
        }

        private Drawable tinted(Drawable drawable, int colour) {
            if (drawable != null) {
                drawable = drawable.mutate();
                drawable.setTint(colour);
            }
            return drawable;
        }

        // MARK: What the content says

        // show takes the field as the content has it, or none.
        void show(String encoded) {
            JSONObject next = null;
            try {
                next = encoded == null ? null : new JSONObject(encoded);
            } catch (JSONException e) {
                Log.e("FluidUIView", "text field", e);
            }
            if (next == null) {
                hide();
                return;
            }
            long nextID = next.optLong("id");
            boolean another = !showing || nextID != id;
            if (!another && next.optLong("applied") < sent) {
                return; // what has since been typed is on its way
            }
            field = next;
            id = nextID;
            showing = true;
            quiet = true;
            try {
                take(another);
            } finally {
                quiet = false;
            }
            place();
            if (another) {
                markStart = markEnd = 0;
                setVisibility(VISIBLE);
                requestFocus();
                if (!readOnly) {
                    showKeyboard();
                }
            }
        }

        // take makes the copy of the text as the content has it.
        private void take(boolean another) {
            String text = field.optString("text");
            boolean nextMultiline = field.optBoolean("multiline"), nextPassword = field.optBoolean("password");
            readOnly = field.optBoolean("readOnly");
            if (another || nextMultiline != multiline || nextPassword != password) {
                multiline = nextMultiline;
                password = nextPassword;
                int type = InputType.TYPE_CLASS_TEXT;
                if (multiline) {
                    type |= InputType.TYPE_TEXT_FLAG_MULTI_LINE;
                } else if (password) {
                    type |= InputType.TYPE_TEXT_VARIATION_PASSWORD;
                }
                setInputType(type);
                // Marks in a password's place would not be laid out as the content's are.
                setTransformationMethod(null);
                setHorizontallyScrolling(!multiline);
            }
            // Text that cannot be changed is selected and copied without a keyboard.
            setShowSoftInputOnFocus(!readOnly);
            rows.read(field.optJSONArray("rows"), getResources().getDisplayMetrics().density);
            Editable e = getText();
            if (another || Math.abs(text.length() - e.length()) > 64) {
                SpannableStringBuilder b = new SpannableStringBuilder(text);
                rows.apply(b, width(), false);
                setText(b);
            } else if (!text.contentEquals(e)) {
                // Only what differs changes, so the input method goes on.
                int limit = Math.min(text.length(), e.length()), head = 0, tail = 0;
                while (head < limit && text.charAt(head) == e.charAt(head)) {
                    head++;
                }
                while (tail < limit - head && text.charAt(text.length() - 1 - tail) == e.charAt(e.length() - 1 - tail)) {
                    tail++;
                }
                e.replace(head, e.length() - tail, text, head, text.length() - tail);
            }
            if (rows.apply(getText(), width(), true)) {
                // The spans changed in place, and the layout has to be made again.
                respaced = !respaced;
                setLineSpacing(respaced ? 0.0001f : 0, 1);
            }
            int length = getText().length();
            int start = clamp(field.optInt("start"), length), end = clamp(field.optInt("end"), length);
            if (getSelectionStart() != start || getSelectionEnd() != end) {
                if (getSelectionStart() != end || getSelectionEnd() != start) {
                    setSelection(start, end);
                }
            }
            lastStart = getSelectionStart();
            lastEnd = getSelectionEnd();
        }

        private int px(String name) {
            return Math.round((float) field.optDouble(name) * getResources().getDisplayMetrics().density);
        }

        private int width() {
            return Math.max(1, px("w"));
        }

        // place puts the view over the content's field, scrolled so that each row is over
        // the content's.
        void place() {
            if (!showing) {
                return;
            }
            int left = px("x"), top = px("y"), width = width(), height = Math.max(1, px("h"));
            setTextSize(TypedValue.COMPLEX_UNIT_PX, Math.max(1, rows.caretHeight() / 1.172f));
            measure(MeasureSpec.makeMeasureSpec(width, MeasureSpec.EXACTLY), MeasureSpec.makeMeasureSpec(height, MeasureSpec.EXACTLY));
            int x = surface.getLeft() + left, y = surface.getTop() + top;
            layout(x, y, x + width, y + height);
            Layout layout = getLayout();
            if (layout == null || rows.count() == 0) {
                return;
            }
            int line = layout.getLineForOffset(Math.min(rows.start(0), getText().length()));
            fixedX = left - rows.left();
            fixedY = layout.getLineTop(line) - (rows.top(0) - top);
            super.scrollTo(fixedX, fixedY);
        }

        // The content scrolls its text. The view stays with it.
        @Override
        public void scrollTo(int x, int y) {
            super.scrollTo(fixedX, fixedY);
        }

        private void hide() {
            if (!showing) {
                return;
            }
            showing = false;
            field = null;
            dismissMagnifier();
            boolean focused = isFocused();
            quiet = true;
            setText("");
            quiet = false;
            setVisibility(GONE);
            // Another of the content's fields may have the keyboard by now.
            if (focused && !textInputActive) {
                hideSoftInput();
                FluidUIView.this.requestFocus();
            }
        }

        private void showKeyboard() {
            if (FluidUIView.this.hasWindowFocus()) {
                InputMethodManager imm = (InputMethodManager) getContext().getSystemService(Context.INPUT_METHOD_SERVICE);
                imm.showSoftInput(this, 0);
            }
        }

        // MARK: What the person does

        @Override
        protected void onSelectionChanged(int start, int end) {
            super.onSelectionChanged(start, end);
            if (rows == null || quiet || !showing) {
                return; // it is being made, or the content said so
            }
            // The end that moved is the caret, which the field keeps in view.
            int anchor = start, caret = end;
            if (end == lastEnd && start != lastStart) {
                anchor = end;
                caret = start;
            }
            nativeEditSelect(++sent, id, anchor, caret);
            magnify(start, end, caret);
            lastStart = start;
            lastEnd = end;
            reportMark();
        }

        // reportMark says what the input method is composing.
        private void reportMark() {
            if (rows == null || quiet || !showing) {
                return;
            }
            Editable e = getText();
            int start = Math.max(0, BaseInputConnection.getComposingSpanStart(e));
            int end = Math.max(start, BaseInputConnection.getComposingSpanEnd(e));
            if (start == end) {
                start = end = 0;
            }
            if (start != markStart || end != markEnd) {
                markStart = start;
                markEnd = end;
                nativeEditMark(++sent, id, start, end);
            }
        }

        private void key(int code) {
            typedAt = SystemClock.uptimeMillis();
            nativeEditKey(++sent, code);
        }

        @Override
        public InputConnection onCreateInputConnection(EditorInfo outAttrs) {
            if (readOnly) {
                return null;
            }
            InputConnection connection = super.onCreateInputConnection(outAttrs);
            if (connection == null) {
                return null;
            }
            return new InputConnectionWrapper(connection, false) {
                // An input method commits Return as a line break after the text it
                // finishes. What Return does is the content's to say.
                @Override
                public boolean commitText(CharSequence text, int newCursorPosition) {
                    typedAt = SystemClock.uptimeMillis();
                    if (text != null && text.length() > 0 && text.charAt(text.length() - 1) == '\n') {
                        boolean result = super.commitText(text.subSequence(0, text.length() - 1), newCursorPosition);
                        key(KeyEvent.KEYCODE_ENTER);
                        return result;
                    }
                    return super.commitText(text, newCursorPosition);
                }

                @Override
                public boolean performEditorAction(int action) {
                    key(KeyEvent.KEYCODE_ENTER);
                    return true;
                }

                // Nothing is before the caret: the content may have something to do.
                @Override
                public boolean deleteSurroundingText(int before, int after) {
                    if (before > 0 && after == 0 && atStart()) {
                        key(KeyEvent.KEYCODE_DEL);
                        return true;
                    }
                    return super.deleteSurroundingText(before, after);
                }

                @Override
                public boolean setSelection(int start, int end) {
                    typedAt = SystemClock.uptimeMillis();
                    return super.setSelection(start, end);
                }

                @Override
                public boolean finishComposingText() {
                    boolean result = super.finishComposingText();
                    reportMark();
                    return result;
                }

                @Override
                public boolean setComposingRegion(int start, int end) {
                    boolean result = super.setComposingRegion(start, end);
                    reportMark();
                    return result;
                }

                @Override
                public boolean endBatchEdit() {
                    boolean result = super.endBatchEdit();
                    reportMark();
                    return result;
                }
            };
        }

        private boolean atStart() {
            return getSelectionStart() == 0 && getSelectionEnd() == 0;
        }

        // contentTakes reports a key that the content acts on rather than the field.
        private boolean contentTakes(int code) {
            switch (code) {
                case KeyEvent.KEYCODE_TAB:
                case KeyEvent.KEYCODE_ESCAPE:
                case KeyEvent.KEYCODE_PAGE_UP:
                case KeyEvent.KEYCODE_PAGE_DOWN:
                    return true;
                case KeyEvent.KEYCODE_DPAD_UP:
                case KeyEvent.KEYCODE_DPAD_DOWN:
                    return !multiline;
            }
            return false;
        }

        @Override
        public boolean onKeyDown(int code, KeyEvent event) {
            typedAt = SystemClock.uptimeMillis();
            switch (code) {
                case KeyEvent.KEYCODE_ENTER:
                case KeyEvent.KEYCODE_NUMPAD_ENTER:
                    key(KeyEvent.KEYCODE_ENTER);
                    return true;
                case KeyEvent.KEYCODE_DEL:
                    if (atStart()) {
                        key(code);
                        return true;
                    }
                    break;
            }
            if (contentTakes(code)) {
                if (event.getRepeatCount() == 0) {
                    pressed.add(code);
                    nativeKey(code, true);
                }
                return true;
            }
            if (readOnly && event.isPrintingKey() && !event.isCtrlPressed() || readOnly && (code == KeyEvent.KEYCODE_DEL || code == KeyEvent.KEYCODE_FORWARD_DEL)) {
                return true;
            }
            return super.onKeyDown(code, event);
        }

        @Override
        public boolean onKeyUp(int code, KeyEvent event) {
            if (pressed.remove(code)) {
                nativeKey(code, false);
                return true;
            }
            if (code == KeyEvent.KEYCODE_ENTER || code == KeyEvent.KEYCODE_NUMPAD_ENTER) {
                return true;
            }
            return super.onKeyUp(code, event);
        }

        // Text that cannot be changed, and a password, keep to what may be done to them.
        private boolean allows(int item) {
            if (item == android.R.id.cut) {
                return !readOnly && !password;
            }
            if (item == android.R.id.copy || Build.VERSION.SDK_INT >= 23 && item == android.R.id.shareText) {
                return !password;
            }
            if (item == android.R.id.paste || Build.VERSION.SDK_INT >= 23 && item == android.R.id.pasteAsPlainText || Build.VERSION.SDK_INT >= 23 && item == android.R.id.replaceText) {
                return !readOnly;
            }
            return true;
        }

        @Override
        public boolean onTextContextMenuItem(int item) {
            return !allows(item) || super.onTextContextMenuItem(item);
        }

        private class MenuFilter implements ActionMode.Callback {
            @Override
            public boolean onCreateActionMode(ActionMode mode, Menu menu) {
                return true;
            }

            @Override
            public boolean onPrepareActionMode(ActionMode mode, Menu menu) {
                for (int i = menu.size() - 1; i >= 0; i--) {
                    MenuItem item = menu.getItem(i);
                    // What other applications offer would be given a password.
                    if (!allows(item.getItemId()) || password && item.getIntent() != null) {
                        item.setVisible(false);
                    }
                }
                return true;
            }

            @Override
            public boolean onActionItemClicked(ActionMode mode, MenuItem item) {
                return false;
            }

            @Override
            public void onDestroyActionMode(ActionMode mode) {
            }
        }

        // MARK: Touches

        // The field's touches are its own, but a finger that drags up or down before it
        // has been held scrolls what the field is in, or its own text.
        @Override
        public boolean onTouchEvent(MotionEvent e) {
            float dx = getLeft() - surface.getLeft(), dy = getTop() - surface.getTop();
            switch (e.getActionMasked()) {
                case MotionEvent.ACTION_DOWN:
                    downX = e.getX();
                    downY = e.getY();
                    downAt = e.getEventTime();
                    scrolling = false;
                    break;
                case MotionEvent.ACTION_MOVE:
                    float movedX = Math.abs(e.getX() - downX), movedY = Math.abs(e.getY() - downY);
                    boolean held = e.getEventTime() - downAt >= ViewConfiguration.getLongPressTimeout();
                    if (!scrolling && !held && !isMouse(e) && movedY > movedX && movedY > SCROLL_SLOP * getResources().getDisplayMetrics().density) {
                        scrolling = true;
                        MotionEvent cancel = MotionEvent.obtain(e);
                        cancel.setAction(MotionEvent.ACTION_CANCEL);
                        super.onTouchEvent(cancel);
                        cancel.recycle();
                        nativeTouch(e.getPointerId(0), TOUCH_DOWN, downX + dx, downY + dy);
                    }
                    break;
            }
            if (!scrolling) {
                return super.onTouchEvent(e);
            }
            boolean ended = e.getActionMasked() == MotionEvent.ACTION_UP || e.getActionMasked() == MotionEvent.ACTION_CANCEL;
            nativeTouch(e.getPointerId(0), ended ? TOUCH_UP : TOUCH_MOVED, e.getX() + dx, e.getY() + dy);
            scrolling = !ended;
            return true;
        }

        // magnify shows the text at an end of the selection that a finger is moving.
        private void magnify(int start, int end, int at) {
            if (Build.VERSION.SDK_INT < 28 || getLayout() == null) {
                return;
            }
            long now = SystemClock.uptimeMillis();
            if (now - typedAt < TYPED_MILLIS) {
                return;
            }
            // A tap moves the caret once, and a drag goes on moving it.
            boolean dragged = start != end && lastStart != lastEnd;
            if (start == end) {
                caretMoves = now - caretMovedAt < 400 ? caretMoves + 1 : 1;
                caretMovedAt = now;
                dragged = caretMoves > 1;
            }
            if (!dragged) {
                return;
            }
            Layout layout = getLayout();
            int line = layout.getLineForOffset(at);
            float x = layout.getPrimaryHorizontal(at) - getScrollX() + getLeft() - surface.getLeft();
            float y = (layout.getLineTop(line) + layout.getLineBottom(line)) / 2f - getScrollY() + getTop() - surface.getTop();
            if (magnifier == null) {
                magnifier = Build.VERSION.SDK_INT >= 29 ? new Magnifier.Builder(surface).build() : new Magnifier(surface);
            }
            ((Magnifier) magnifier).show(x, y);
            removeCallbacks(dismissMagnifier);
            postDelayed(dismissMagnifier, MAGNIFIER_MILLIS);
        }

        private void dismissMagnifier() {
            if (magnifier != null && Build.VERSION.SDK_INT >= 28) {
                ((Magnifier) magnifier).dismiss();
                magnifier = null;
            }
        }
    }

    // Rows is how the content lays out a text field's text, in pixels.
    private static class Rows implements LineHeightSpan {
        private int[] start = new int[0], end = new int[0], top = new int[0], height = new int[0];
        private int[][] x = new int[0][];
        private int caret = 1;

        void read(JSONArray rows, float density) {
            int n = rows == null ? 0 : rows.length();
            start = new int[n];
            end = new int[n];
            top = new int[n];
            height = new int[n];
            x = new int[n][];
            for (int i = 0; i < n; i++) {
                JSONObject row = rows.optJSONObject(i);
                start[i] = row.optInt("start");
                end[i] = row.optInt("end");
                top[i] = Math.round((float) row.optDouble("y") * density);
                // A row ends where the next begins, so that rounding does not add up.
                height[i] = Math.max(1, Math.round((float) (row.optDouble("y") + row.optDouble("h")) * density) - top[i]);
                caret = Math.max(1, Math.round((float) row.optDouble("caretH") * density));
                JSONArray xs = row.optJSONArray("x");
                x[i] = new int[xs == null ? 0 : xs.length()];
                for (int j = 0; j < x[i].length; j++) {
                    x[i][j] = Math.round((float) xs.optDouble(j) * density);
                }
            }
        }

        int count() {
            return start.length;
        }

        int start(int row) {
            return start[row];
        }

        int top(int row) {
            return top[row];
        }

        int left() {
            return x[0].length > 0 ? x[0][0] : 0;
        }

        int caretHeight() {
            return start.length > 0 ? height[0] : caret;
        }

        // apply makes text as wide as the rows have it, a character at a time, and
        // reports whether what was there had to change. A row that wraps is filled, so
        // that nothing after it fits.
        boolean apply(Spannable text, int width, boolean changing) {
            boolean changed = false;
            if (text.getSpanStart(this) != 0 || text.getSpanEnd(this) != text.length()) {
                text.setSpan(this, 0, text.length(), Spanned.SPAN_INCLUSIVE_INCLUSIVE);
            }
            if (changing) {
                for (Advance a : text.getSpans(0, text.length(), Advance.class)) {
                    if (text.getSpanStart(a) == text.getSpanEnd(a)) {
                        text.removeSpan(a);
                    }
                }
            }
            for (int row = 0; row < start.length; row++) {
                boolean wraps = row + 1 < start.length && start[row + 1] == end[row];
                int[] at = x[row];
                for (int i = start[row]; i < end[row] && i < text.length(); ) {
                    int next = i + Character.charCount(Character.codePointAt(text, i));
                    // What follows without an advance is part of the same character.
                    while (next < end[row] && at(at, next - start[row] + 1) == at(at, next - start[row])) {
                        next++;
                    }
                    next = Math.min(next, text.length());
                    int advance = at(at, next - start[row]) - at(at, i - start[row]);
                    if (wraps && next >= end[row]) {
                        advance = Math.max(advance, width - (at(at, i - start[row]) - at(at, 0)));
                    }
                    Advance[] was = text.getSpans(i, next, Advance.class);
                    if (was.length == 1 && text.getSpanStart(was[0]) == i && text.getSpanEnd(was[0]) == next) {
                        changed |= was[0].px != advance;
                        was[0].px = advance;
                    } else {
                        for (Advance a : was) {
                            text.removeSpan(a);
                        }
                        text.setSpan(new Advance(advance), i, next, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    }
                    i = next;
                }
            }
            return changed;
        }

        private static int at(int[] x, int i) {
            return x.length == 0 ? 0 : x[Math.min(Math.max(i, 0), x.length - 1)];
        }

        @Override
        public void chooseHeight(CharSequence text, int from, int to, int v, int lineHeight, Paint.FontMetricsInt fm) {
            int h = caretHeight();
            for (int row = 0; row < start.length; row++) {
                if (from >= start[row] && from <= end[row]) {
                    h = height[row];
                }
            }
            fm.descent = fm.bottom = h / 5;
            fm.ascent = fm.top = fm.descent - h;
            fm.leading = 0;
        }
    }

    // Advance is a character's width, with nothing drawn in it.
    private static class Advance extends ReplacementSpan {
        int px;

        Advance(int px) {
            this.px = px;
        }

        @Override
        public int getSize(Paint paint, CharSequence text, int start, int end, Paint.FontMetricsInt fm) {
            return px;
        }

        @Override
        public void draw(Canvas canvas, CharSequence text, int start, int end, float x, int top, int y, int bottom, Paint paint) {
        }
    }

    // MARK: Rendering, on GLSurfaceView's thread

    private class Renderer implements GLSurfaceView.Renderer {
        @Override
        public void onSurfaceCreated(GL10 gl, EGLConfig config) {
            nativeSurfaceCreated();
        }

        @Override
        public void onSurfaceChanged(GL10 gl, int width, int height) {
            nativeSurfaceChanged(width, height, getResources().getDisplayMetrics().density);
        }

        @Override
        public void onDrawFrame(GL10 gl) {
            nativeDrawFrame();
        }
    }

    private static class ConfigChooser implements GLSurfaceView.EGLConfigChooser {
        // EGL_OPENGL_ES2_BIT is in EGL14, not EGL10. It serves ES 3 contexts too.
        private static final int EGL_OPENGL_ES2_BIT = 4;

        @Override
        public EGLConfig chooseConfig(EGL10 egl, EGLDisplay display) {
            int[][] attempts = {
                {EGL10.EGL_RED_SIZE, 8, EGL10.EGL_GREEN_SIZE, 8, EGL10.EGL_BLUE_SIZE, 8, EGL10.EGL_ALPHA_SIZE, 8,
                    EGL10.EGL_DEPTH_SIZE, 0, EGL10.EGL_STENCIL_SIZE, 8, EGL10.EGL_RENDERABLE_TYPE, EGL_OPENGL_ES2_BIT, EGL10.EGL_NONE},
                {EGL10.EGL_RED_SIZE, 8, EGL10.EGL_GREEN_SIZE, 8, EGL10.EGL_BLUE_SIZE, 8, EGL10.EGL_ALPHA_SIZE, 8,
                    EGL10.EGL_RENDERABLE_TYPE, EGL_OPENGL_ES2_BIT, EGL10.EGL_NONE},
            };
            EGLConfig[] configs = new EGLConfig[1];
            int[] count = new int[1];
            for (int[] attributes : attempts) {
                if (egl.eglChooseConfig(display, attributes, configs, 1, count) && count[0] > 0) {
                    return configs[0];
                }
            }
            throw new IllegalStateException("no RGBA8888 OpenGL ES configuration for the GPU window");
        }
    }
}
