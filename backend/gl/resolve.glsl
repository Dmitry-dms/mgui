#type vertex
#version 420 core

out vec2 vUV;

void main()
{
    // Fullscreen triangle generated from gl_VertexID; no vertex buffer needed.
    vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
    vUV = p;
    gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}

#type fragment
#version 420 core

in vec2 vUV;
out vec4 color;

uniform sampler2D uScene;

float linearToSRGBChannel(float c) {
    return c <= 0.0031308 ? c * 12.92 : 1.055 * pow(c, 1.0 / 2.4) - 0.055;
}

void main()
{
    vec4 ui = texture(uScene, vUV);
    // The offscreen buffer holds premultiplied linear color; restore straight
    // alpha so the sRGB blend over the application framebuffer is correct.
    vec3 linear = ui.a > 0.0001 ? clamp(ui.rgb / ui.a, 0.0, 1.0) : vec3(0.0);
    color = vec4(
        linearToSRGBChannel(linear.r),
        linearToSRGBChannel(linear.g),
        linearToSRGBChannel(linear.b),
        ui.a);
}
