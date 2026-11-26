#type vertex
#version 420 core

layout (location=0) in vec3 aPos;
layout (location=1) in vec4 aColor;
layout (location=2) in vec2 aTexCoords;

uniform mat4 uProjection;

out vec4 fColor;
out vec2 fTexCoords;

void main()
{
    fColor = aColor;
    fTexCoords = aTexCoords;
    gl_Position = uProjection * vec4(aPos,1.0);
}

#type fragment
#version 420 core

in vec4 fColor;
in vec2 fTexCoords;
out vec4 color;

uniform sampler2D Texture;
uniform int textureType;
uniform int uSRGB;
uniform float uScreenPxRange;

float median(float r, float g, float b) {
    return max(min(r, g), min(max(r, g), b));
}

float screenPxRange() {
    return uScreenPxRange > 0.0 ? uScreenPxRange : 4.5;
}

float srgbToLinearChannel(float c) {
    return c <= 0.04045 ? c / 12.92 : pow((c + 0.055) / 1.055, 2.4);
}

vec3 srgbToLinear(vec3 c) {
    return vec3(srgbToLinearChannel(c.r), srgbToLinearChannel(c.g), srgbToLinearChannel(c.b));
}

void main()
{
    // Vertex colors are authored in sRGB; textures in the sRGB color space are
    // decoded by the sampler. Convert the tint once, then blend in linear space.
    vec4 tint = fColor;
    if (uSRGB == 1) {
        tint.rgb = srgbToLinear(clamp(tint.rgb, 0.0, 1.0));
    }

    vec4 result;
    if (textureType == 1) {
        vec3 msd = texture(Texture, fTexCoords).rgb;
        float sd = median(msd.r, msd.g, msd.b);
        float screenPxDistance = screenPxRange()*(sd - 0.5);
        float opacity = clamp(screenPxDistance + 0.5, 0.0, 1.0);
        result = tint * opacity;
    } else if (textureType == 2) {
        result = tint * texture(Texture, fTexCoords);
    } else if (textureType == 3) {
        // Single-channel coverage atlas: blend once, with straight alpha.
        float coverage = texture(Texture, fTexCoords).r;
        result = vec4(tint.rgb, tint.a * coverage);
    } else {
        result = tint;
    }
    color = result;
}
