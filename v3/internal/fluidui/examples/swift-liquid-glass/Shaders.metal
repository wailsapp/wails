#include <metal_stdlib>
using namespace metal;

struct Parameters {
    float4 viewport;       // physical width, height, backing scale, time
    float4 stage;          // physical top-left x, y, width, height
    float4 material;       // merge distance, clear, reduced transparency, count
    float4 tint;
    float4 interaction;    // normalized pointer x/y, hover, press
    float4 appearance;     // saturation, backdrop mode
};
struct Region { float4 box; float4 radius; }; // center xy, half-size zw
struct VertexOut { float4 position [[position]]; };

vertex VertexOut fullscreen(uint vertexID [[vertex_id]]) {
    const float2 points[] = {float2(-1,-1), float2(3,-1), float2(-1,3)};
    return {float4(points[vertexID], 0, 1)};
}

float roundedDistance(float2 p, float2 halfSize, float radius) {
    float2 q = abs(p) - halfSize + radius;
    return length(max(q, 0.0f)) + min(max(q.x, q.y), 0.0f) - radius;
}

fragment float4 backdrop(VertexOut in [[stage_in]], constant Parameters& u [[buffer(0)]]) {
    float2 p = in.position.xy;
    float2 q = (p-u.stage.xy)/u.stage.zw;
    float coverage = saturate(.5-roundedDistance(p-u.stage.xy-u.stage.zw*.5, u.stage.zw*.5, 22*u.viewport.z));
    float3 rgb = float3(.27,.73,.91);
    q += float2(sin(u.viewport.w*.34)*.055, sin(u.viewport.w*.26)*.04);
    if (u.appearance.y > .5) {
        float2 brickPosition = q*float2(17,9);
        float row = floor(brickPosition.y);
        brickPosition.x += fmod(row,2.0f)*.5;
        float2 tile = fract(brickPosition);
        float mortar = smoothstep(.04,.08,min(min(tile.x,1-tile.x),min(tile.y,1-tile.y)));
        float3 brick = mix(float3(.71,.36,.21),float3(.88,.58,.38),fract(sin(floor(brickPosition.x)*13+row*7)*1453));
        rgb = mix(float3(.83,.80,.70),brick,mortar);
    } else {
        for (int i=0;i<13;i++) {
            float a = float(i)*2.399;
            float2 center = float2(.18+sin(a)*.22,.46+cos(a)*.50);
            float petal = 1-smoothstep(.115,.155,length((q-center)*float2(.9,1)));
            rgb = mix(rgb,mix(float3(.67,.06,.30),float3(1,.67,.76),float(i)/13),petal);
        }
        for (int i=0;i<9;i++) {
            float fi = float(i), cy = .07+fi*.125;
            float branch = (1-smoothstep(.004,.011,abs(q.y-cy-(q.x-.62)*.34)))*smoothstep(.47,.55,q.x);
            rgb = mix(rgb,float3(.36,.25,.12),branch);
            float leaf = 1-smoothstep(.85,1.0,length((q-float2(.70+sin(fi*5)*.18,cy+.03))*float2(15,32)));
            rgb = mix(rgb,float3(.57,.51,.15),leaf);
        }
    }
    return float4(mix(float3(.965,.965,.973),rgb,coverage),1);
}

constexpr sampler pixels(coord::pixel, address::clamp_to_edge, filter::linear);

fragment float4 downsample(VertexOut in [[stage_in]], texture2d<float> scene [[texture(0)]]) {
    float2 p = in.position.xy*2;
    return (scene.sample(pixels,p+float2(-.5,-.5))+scene.sample(pixels,p+float2(.5,-.5))+
            scene.sample(pixels,p+float2(-.5,.5))+scene.sample(pixels,p+float2(.5,.5)))*.25;
}

fragment float4 blur(VertexOut in [[stage_in]], texture2d<float> source [[texture(0)]], constant float2& direction [[buffer(0)]]) {
    float2 p = in.position.xy;
    float4 result = source.sample(pixels,p)*.2270270270;
    const float weights[] = {.1945945946,.1216216216,.0540540541,.0162162162};
    for (int i=0;i<4;i++) {
        float2 offset = direction*float(i+1);
        result += (source.sample(pixels,p+offset)+source.sample(pixels,p-offset))*weights[i];
    }
    return result;
}

// Distance plus analytic outward normal, continuous across a smooth union.
float3 roundedField(float2 p, float2 halfSize, float radius) {
    float2 q = abs(p)-halfSize+radius;
    float2 v = max(q,0.0f);
    float2 normal = q.x > q.y ? float2(1,0) : float2(0,1);
    if (dot(v,v) > .000001) normal = normalize(v);
    return float3(length(v)+min(max(q.x,q.y),0.0f)-radius,normal*sign(p));
}

struct Field { float3 value; float2 center; };
Field glassField(float2 p, constant Parameters& u, constant Region* regions) {
    Field result = {roundedField(p-regions[0].box.xy,regions[0].box.zw,regions[0].radius.x),regions[0].box.xy};
    for (int i=1;i<int(u.material.w);i++) {
        float3 next = roundedField(p-regions[i].box.xy,regions[i].box.zw,regions[i].radius.x);
        if (u.material.x > 0) {
            float h = saturate(.5+.5*(result.value.x-next.x)/u.material.x);
            result.value = mix(result.value,next,h)-float3(u.material.x*h*(1-h),0,0);
            result.center = mix(result.center,regions[i].box.xy,h);
        } else if (next.x < result.value.x) {
            result = {next,regions[i].box.xy};
        }
    }
    return result;
}

fragment float4 material(VertexOut in [[stage_in]], constant Parameters& u [[buffer(0)]],
                         constant Region* regions [[buffer(1)]], texture2d<float> scene [[texture(0)]],
                         texture2d<float> softened [[texture(1)]]) {
    float2 p = in.position.xy;
    float4 background = scene.sample(pixels,p);
    if (u.material.w < 1) return background;
    Field field = glassField(p,u,regions);
    float coverage = saturate(.5-field.value.x);
    float scale = u.viewport.z;
    float shadowDistance = glassField(p-float2(0,3*scale),u,regions).value.x;
    float shadow = exp(-max(shadowDistance,0.0f)/(4*scale))*.14*(1-coverage);
    background.rgb *= 1-shadow;
    if (coverage <= 0) return background;
    float2 normal = field.value.yz/max(length(field.value.yz),.00001f);
    float depth = max(-field.value.x,0.0f)/scale;
    float edge = exp(-depth/9);
    bool clear = u.material.y > .5;
    float bend = (11+u.interaction.w*3)*edge*sqrt(saturate(depth/2))*scale;
    float2 refracted = p-(p-field.center)*(clear?.08:.06)-normal*bend;
    float4 sharp = scene.sample(pixels,refracted);
    float4 soft = softened.sample(pixels,refracted*.5);
    float4 base = mix(sharp,soft,(clear?.85:.88)*(1-edge*.65));
    float2 dispersion = normal*edge*.65*scale;
    base.r = mix(base.r,scene.sample(pixels,refracted+dispersion).r,edge*.5);
    base.b = mix(base.b,scene.sample(pixels,refracted-dispersion).b,edge*.5);
    // Match CSS-style saturation on straight RGB, before tint and lighting.
    float3 rgb = base.rgb/max(base.a,.00001f);
    float luma = dot(rgb,float3(.213,.715,.072));
    rgb = mix(float3(luma),rgb,u.appearance.x);
    float lift = clear?.025:.075;
    rgb = mix(rgb,float3(1),lift*(1-luma*.65));
    if (u.material.z > .5) rgb = float3(.94);
    rgb = mix(rgb,u.tint.rgb,u.tint.a);
    float2 light = normalize(float2(-.45,-.85)+u.interaction.xy*u.interaction.z*.75);
    float highlight = pow(max(dot(normal,light),0.0f),3.0f);
    float rim = exp(-depth/1.25)*(.15+highlight*.45);
    float inner = exp(-depth/6)*highlight*(.035+u.interaction.z*.045+u.interaction.w*.07);
    rgb = mix(rgb,float3(1),clamp(rim+inner,0.0f,.85f));
    rgb *= 1-exp(-depth/2.5)*(1-highlight)*.10;
    return float4(mix(background.rgb,saturate(rgb),coverage),1);
}
