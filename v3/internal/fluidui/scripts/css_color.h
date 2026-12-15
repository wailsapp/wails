// Chromium 151 converts Oklch through XYZ D50 using float arithmetic.
// Equations and constants: ui/gfx/color_conversions.cc and skia/ext/skcms_ext.cc.
// The Chromium sources are Copyright The Chromium Authors, BSD-3-Clause.
// See Chromium-LICENSE in this directory.
#include "include/core/SkColorSpace.h"
#include "modules/skcms/skcms.h"
#include <array>
#include <cmath>

static std::array<float,3> css_mul(const skcms_Matrix3x3& m,const std::array<float,3>& v) {
    return {m.vals[0][0]*v[0]+m.vals[0][1]*v[1]+m.vals[0][2]*v[2],
            m.vals[1][0]*v[0]+m.vals[1][1]*v[1]+m.vals[1][2]*v[2],
            m.vals[2][0]*v[0]+m.vals[2][1]*v[1]+m.vals[2][2]*v[2]};
}
static float css_srgb(float x) {
    const auto& f=SkNamedTransferFn::kSRGB;
    // Invert sRGB with powf, avoiding skcms's approximate power function.
    const float d=f.c*f.d+f.f, g=1.f/f.g, a=std::pow(f.a,-f.g);
    const float b=-a*f.e;
    const float end=std::pow(f.a+f.b,f.g)+f.e;
    const float e=1.f-std::pow(a*end+b,g);
    const float sign=x<0?-1.f:1.f, absolute=std::abs(x);
    return sign*(absolute<=d?(absolute-f.f)/f.c:std::pow(std::max(a*absolute+b,0.f),g)+e);
}
EXPORT void wails_css_oklch(float l,float c,float h,float* out) {
    const skcms_Matrix3x3 lab={{{.99999999845051981432f,.39633779217376785678f,.21580375806075880339f},
                              {1.0000000088817607767f,-.1055613423236563494f,-.063854174771705903402f},
                              {1.0000000546724109177f,-.089484182094965759684f,-1.2914855378640917399f}}};
    const skcms_Matrix3x3 xyz_lms={{{.8190224432164319f,.3619062562801221f,-.12887378261216414f},
                                  {.0329836671980271f,.9292868468965546f,.03614466816999844f},
                                  {.048177199566046255f,.26423952494422764f,.6335478258136937f}}};
    const float radians=h*(3.14159265358979323846f/180.f);
    auto v=css_mul(lab,{l,c*std::cos(radians),c*std::sin(radians)});
    for(auto& x:v)x=x*x*x;
    skcms_Matrix3x3 inverse,adapt;
    skcms_Matrix3x3_invert(&xyz_lms,&inverse);
    v=css_mul(inverse,v);
    skcms_AdaptToXYZD50(.3127f,.3290f,&adapt);
    v=css_mul(adapt,v);
    skcms_Matrix3x3_invert(&SkNamedGamut::kSRGB,&inverse);
    v=css_mul(inverse,v);
    for(int i=0;i<3;i++)out[i]=css_srgb(v[i]);
    out[3]=1.f;
}
