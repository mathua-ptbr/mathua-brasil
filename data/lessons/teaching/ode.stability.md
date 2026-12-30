# Estabilidade de Equilíbrios

**Equilíbrio:** $x^*$ com $f(x^*) = 0$ para $x' = f(x)$. **Estável** significa que soluções próximas permanecem próximas; **assintoticamente estável** acrescenta a convergência para $x^*$; **instável** significa que alguma solução próxima escapa.

## Resolvido: decaimento em x' = -2x

Resolva $x' = -2x$ a partir de $x(0) = x_0$:
1. Separe: $x(t) = x_0 e^{-2t}$.
2. Razão após uma unidade de tempo: $x(1)/x(0) = e^{-2} \approx 0,135$.
3. Todo ponto de partida encolhe em direção a 0, logo 0 é assintoticamente estável.

Assim, uma constante de taxa negativa é uma contração: o equilíbrio puxa todos os pontos de partida próximos para dentro.

## Resolvido: contando equilíbrios de x' = 4 - x^2

Encontre e classifique os equilíbrios de $x' = 4 - x^2$:
1. Faça $4 - x^2 = 0$: equilíbrios em $x = 2$ e $x = -2$.
2. Entre eles, $x' > 0$ (fluxo para a direita); fora deles, $x' < 0$ (fluxo para a esquerda).
3. Logo $x = 2$ atrai pela esquerda e $x = -2$ repele pela direita: ambos semiestáveis, nenhum assintoticamente estável.

Assim, contar (zero, um ou dois equilíbrios conforme $\mu$ varia) vem antes de classificar.

## A linearização decide os casos hiperbólicos

Para $x' = Ax$, a origem é assintoticamente estável quando todo autovalor tem parte real negativa, e instável quando algum tem parte real positiva. O método indireto de Lyapunov estende isso: o jacobiano em um equilíbrio o classifica sempre que nenhum autovalor está sobre o eixo imaginário. Centros (puramente imaginários) permanecem estáveis, mas nunca assintoticamente estáveis.
