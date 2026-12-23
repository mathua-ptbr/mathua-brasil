# Transformações de Variáveis Aleatórias

**Transformação:** Se $Y = g(X)$ para uma função $g$ estritamente monótona e diferenciável, então a densidade de $Y$ é $f_Y(y) = f_X(g^{-1}(y))\,|\tfrac{d}{dy}g^{-1}(y)|$.

## Mudança de variáveis

Uma transformação desloca a massa de probabilidade da escala de $X$ para a escala de $Y$. A função inversa reposiciona a densidade, e a derivada da inversa corrige o quanto a transformação estica ou comprime o eixo. O valor absoluto mantém a densidade positiva independentemente de $g$ ser crescente ou decrescente, e a correção é o fator suave de mudança de variáveis do cálculo.

## Exemplo resolvido: uma aplicação linear

Se $X$ é uniforme no intervalo unitário, então $Y = aX + b$ é uniforme no intervalo de $b$ a $a + b$. A inversa é $y \mapsto (y - b)/a$, cuja derivada é constante, de modo que a densidade permanece constante e o intervalo simplesmente se desloca e se estica. A probabilidade de que $Y$ seja no máximo um determinado valor é, então, a mesma proporção linear de antes da transformação.

## Variância sob mudança de escala

Para uma transformação linear, o efeito sobre os dois primeiros momentos é exato: $E[aX + b] = aE[X] + b$ e $\operatorname{Var}(aX + b) = a^2\operatorname{Var}(X)$. A constante aditiva desloca a posição e desaparece da variância, enquanto o multiplicador escala a dispersão pelo seu quadrado. Esta é a regra da transformação linear em sua forma mais utilizada.
