# O Referencial de Frenet

**Referencial de Frenet:** Em um ponto de uma curva espacial regular, o vetor tangente unitário $T = r'/\lVert r'\rVert$, o vetor normal unitário $N = T'/\lVert T'\rVert$ e o vetor binormal unitário $B = T \times N$ formam um referencial ortonormal $(T, N, B)$. O binormal também pode ser calculado como $B = (r' \times r'')/\lVert r' \times r''\rVert$.

## Três vetores unitários perpendiculares

$T$ aponta ao longo do movimento, $N$ aponta para o centro de curvatura e $B$ completa o terno orientado positivamente (regra da mão direita). O referencial muda ao longo da curva, e as equações de Frenet-Serret descrevem essa mudança usando a curvatura e a torção. A ordem do terno importa: trocar dois vetores muda o sinal do produto vetorial.

## Resolvido: o referencial de uma circunferência

1. Para $r(t) = (\cos t, \sin t, 0)$, temos $r' = (-\sin t, \cos t, 0)$ e $\lVert r'\rVert = 1$.
2. $T = (-\sin t, \cos t, 0)$; $T' = (-\cos t, -\sin t, 0)$, logo $N = (-\cos t, -\sin t, 0)$.
3. $B = T \times N = (0, 0, 1)$, e a torção é zero porque a circunferência é plana.

Em $t = 0$, isso fornece $T = (0,1,0)$, $N = (-1,0,0)$ e $B = (0,0,1)$.

## Por que o binormal importa

$B$ é o vetor normal ao plano osculador, então é o vetor em torno do qual a torção gira. As questões geradas pedem o referencial completo, $T$, $N$ e depois $B$, inseridos como as nove componentes $(T_x, T_y, T_z, N_x, N_y, N_z, B_x, B_y, B_z)$, e $B$ está definido apenas onde $r' \times r''$ é não nulo. Quando a curva é plana, $B$ é constante; quando ela se torce, $B$ se move e a torção mede essa taxa.
