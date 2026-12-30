# Convolução e Transformadas de Laplace

**Convolução:** para funções $f, g$ em $[0, \infty)$, a integral do tipo produto $(f*g)(t) = \int_0^t f(\tau) g(t-\tau) d\tau$. Sua transformada de Laplace é um produto comum: $L(f*g) = L(f) \cdot L(g)$.

## Resolvido: um convolvido com um

Calcule $(1*1)(t)$:
1. Substitua $f = g = 1$: $(1*1)(t) = \int_0^t 1 \cdot 1 \, d\tau$.
2. O integrando é 1, então a integral é $t$.
3. Verifique via Laplace: $L(1) = 1/s$, produto $1/s^2$, cujo inverso é $t$.

Assim, convolver a função constante com ela mesma gera a rampa $t$.

## Resolvido: Laplace de uma convolução

Tome $L(f) = 1/s$ e $L(g) = 1/s$:
1. Pelo teorema da convolução, $L(f*g) = (1/s)(1/s) = 1/s^2$.
2. Inverta: $1/s^2$ é a transformada de $t$.
3. Logo $(f*g)(t) = t$ sem nunca fazer a integral no domínio do tempo.

Assim, o teorema troca uma integral por uma multiplicação mais uma consulta à tabela.

## Resolvido: um convolvido com uma exponencial

Tome $f(t) = 1$ e $g(t) = e^t$:
1. Transformadas: $L(f) = 1/s$, $L(g) = 1/(s-1)$, então $L(f*g) = 1/(s(s-1))$.
2. Frações parciais: $1/(s-1) - 1/s$.
3. Inverta termo a termo: $e^t - 1$. Verificação direta: $\int_0^t e^{\tau} d\tau = e^t - 1$.

Assim, a convolução é comutativa ($f*g = g*f$) e associativa, espelhando exatamente a multiplicação no domínio da transformada.
