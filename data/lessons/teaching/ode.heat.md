# Equação do Calor e Separação de Variáveis

**Equação do calor:** $u_t = k u_{xx}$ em uma barra $[0, L]$. **Separação:** assume-se $u = X(x)T(t)$; então $X''/X = T'/(kT) = -\lambda$, uma EDO por fator.

## Resolvido: separação em duas EDOs

Substitua $u = X(x)T(t)$ em $u_t = k u_{xx}$:
1. Obtém-se $X T' = k X'' T$, depois divide-se por $kXT$: $T'/(kT) = X''/X$.
2. O lado esquerdo depende apenas de $t$, o direito apenas de $x$, ambos iguais a uma constante $-\lambda$.
3. Assim $T' = -k\lambda T$ dá $T = C e^{-k\lambda t}$, e $X'' + \lambda X = 0$ carrega a forma espacial.

Portanto a separação troca uma EDP por uma EDO de decaimento no tempo e uma EDO de oscilação no espaço.

## Resolvido: modos em uma barra unitária

Tome $L = \pi$ com extremidades fixadas em zero:
1. $X'' + \lambda X = 0$ com $X(0) = X(\pi) = 0$ força $\lambda_n = n^2$ e $X_n = \sin(nx)$.
2. Cada modo decai como $e^{-k n^2 t}$: quanto maior o $n$, mais rápido ele morre.
3. O dado inicial $u(x, 0) = \sin x$ já é o modo um, então $u(x, t) = e^{-kt} \sin x$.

Assim uma senoide pura apenas se desvanece no lugar, e dados gerais são uma soma de tais modos que se desvanecem.

## Suavização e o princípio do máximo

Picos de calor não podem ficar no interior da barra: o máximo no espaço-tempo vive na fronteira (dado inicial ou extremidades da barra). Mesmo dados iniciais irregulares tornam-se instantaneamente suaves para $t > 0$, a difusão alisa cada canto.
