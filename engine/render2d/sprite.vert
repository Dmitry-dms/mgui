#version 420 core

layout (location=0) in vec2 aPos;
layout (location=1) in vec4 aColor;
layout (location=2) in vec2 aUV;

uniform mat4 uProjection;

out vec4 vColor;
out vec2 vUV;

void main()
{
    vColor = aColor;
    vUV = aUV;
    gl_Position = uProjection * vec4(aPos, 0.0, 1.0);
}
