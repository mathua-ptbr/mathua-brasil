# Funções Analíticas

**Analítica:** $f$ é analítica (holomorfa) em um domínio $D$ se for diferenciável no sentido complexo em todos os pontos de $D$. De forma equivalente, satisfaz as equações de Cauchy-Riemann com derivadas parciais contínuas, ou é dada localmente por uma série de potências convergente.

## Resolvido: z ao quadrado é inteira

Verifique $f(z)=z^2$ com $u=x^2-y^2$ e $v=2xy$:
1. Calcule as derivadas parciais: $u_x=2x$, $v_y=2x$, $u_y=-2y$, $v_x=2y$.
2. Verifique as equações de Cauchy-Riemann: $u_x=v_y$ e $u_y=-v_x$ em todos os pontos.
3. Derive diretamente: $f'(z)=2z$ existe em todos os pontos.

Portanto $z^2$ é analítica em todo o $\mathbb C$; em geral, todo polinômio é inteiro, com derivada obtida pela regra usual das potências.

## Resolvido: o conjugado não é analítico em ponto algum

Verifique $f(z)=\bar{z}$ com $u=x$ e $v=-y$:
1. Calcule as derivadas parciais: $u_x=1$ e $v_y=-1$.
2. Compare: $u_x \ne v_y$, logo as equações de Cauchy-Riemann falham em todos os pontos.
3. Conclua que não existe derivada complexa em ponto algum.

Assim, a continuidade é muito mais fraca que a analiticidade: $\bar{z}$ é suave como aplicação real, mas holomorfa em nenhum ponto.

## Resolvido: o módulo ao quadrado é analítico apenas em zero

Verifique $f(z)=|z|^2$ com $u=x^2+y^2$ e $v=0$:
1. Calcule as derivadas parciais: $u_x=2x$, $v_y=0$, $u_y=2y$, $v_x=0$.
2. Imponha as equações de Cauchy-Riemann: $2x=0$ e $2y=0$, o que força $x=y=0$.
3. Observe que as equações valem apenas na origem, nunca em uma vizinhança.

Portanto, as equações de Cauchy-Riemann em um ponto isolado não tornam $f$ analítica ali: a analiticidade exige diferenciabilidade em toda uma vizinhança e, de fato, uma função analítica em todos os pontos é infinitamente diferenciável.
