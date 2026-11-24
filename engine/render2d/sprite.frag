#version 420 core

in vec4 vColor;
in vec2 vUV;
out vec4 color;

uniform sampler2D uTexture;

void main()
{
    color = vColor * texture(uTexture, vUV);
}
