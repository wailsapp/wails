//
//  message.h
//  test
//
//  Created by Lea Anthony on 14/10/21.
//

#ifndef export_h
#define export_h


#ifdef __cplusplus
extern "C"
{
#endif

void processMessage(const char *);
void processBindingMessage(const char *, const char *, bool);
void processURLRequest(void *, void*);
void processMessageDialogResponse(int);
void processOpenFileDialogResponse(const char*);
void processSaveFileDialogResponse(const char*);
void processCallback(int);
void processMenuItemFreed(int);

#ifdef __cplusplus
}
#endif


#endif /* export_h */
