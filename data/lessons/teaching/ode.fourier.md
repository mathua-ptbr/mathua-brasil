# Transformadas de Fourier e EDOs

**Transformada de Fourier:** $\hat{y}(\omega) = \int_{-\infty}^{\infty} y(t) e^{-i\omega t} dt$, com $F(y') = i\omega \hat{y}$ e $F(y'') = -\omega^2 \hat{y}$. A derivação torna-se multiplicação, de modo que EDOs de coeficientes constantes se tornam álgebra em frequência.

## Resolvido: derivadas viram fatores

Verifique que $F(y') = i\omega \hat{y}$:
1. Escreva $F(y') = \int_{-\infty}^{\infty} y'(t) e^{-i\omega t} dt$.
2. Integre por partes: os termos de fronteira se anulam para $y$ decrescente, restando $i\omega \int y e^{-i\omega t} dt$.
3. Essa integral é $\hat{y}$, logo $F(y') = i\omega \hat{y}$; aplicando duas vezes obtém-se $F(y'') = -\omega^2 \hat{y}$.

Assim, cada derivada apenas multiplica a transformada por $i\omega$.

## Resolvido: uma EDO transformada em divisão

Resolva $y'' + 4y = f(t)$ em frequência:
1. Transforme ambos os lados: $(-\omega^2 + 4)\hat{y} = \hat{f}$.
2. Divida: $\hat{y} = \hat{f} / (4 - \omega^2)$.
3. Inverta o resultado pela integral de inversão de Fourier para recuperar $y(t)$.

Assim, o operador diferencial $d^2/dt^2 + 4$ atua como o número $4 - \omega^2$ sobre cada frequência.

## Convolução e inversão

Fourier também transforma a convolução em um produto, $F(f*g) = F(f)F(g)$, e é assim que as funções de Green entram: a resposta ao impulso $\hat{y} = 1/(1 - \omega^2)$ para $y'' + y = \delta$ inverte-se para a oscilação $\sin t$ acionada em zero. Transforme, divida, inverta, esse é todo o método.
