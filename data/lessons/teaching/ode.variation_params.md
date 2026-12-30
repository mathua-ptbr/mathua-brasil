# Variação dos Parâmetros

**Variação dos parâmetros:** para $y'' + p(x)y' + q(x)y = g(x)$ com base homogênea $y_1, y_2$ e wronskiano $W = y_1 y_2' - y_1' y_2$, uma solução particular é $y_p = u_1 y_1 + u_2 y_2$, em que $u_1' = -y_2 g/W$ e $u_2' = y_1 g/W$. Funciona para qualquer $g$, mesmo onde os coeficientes a determinar falham.

## Resolvido: o wronskiano de cosseno e seno

Calcule $W$ para $y_1 = \cos x$, $y_2 = \sin x$:
1. Derivadas: $y_1' = -\sin x$, $y_2' = \cos x$.
2. $W = \cos x \cdot \cos x - (-\sin x) \cdot \sin x = \cos^2 x + \sin^2 x$.
3. Logo $W = 1$: constante, nunca nulo, o par é independente em toda parte.

Assim, essa base é tão limpa quanto possível: wronskiano unitário, sem pontos de anulamento.

## Resolvido: um termo forçante constante

Resolva $y'' + y = 1$ com a mesma base:
1. Taxas: $u_1' = -\sin x \cdot 1/1 = -\sin x$; $u_2' = \cos x \cdot 1/1 = \cos x$.
2. Integre: $u_1 = \cos x$, $u_2 = \sin x$ (descarte as constantes, elas reconstroem a parte homogênea).
3. Monte: $y_p = \cos^2 x + \sin^2 x = 1$. Verifique: $y_p'' + y_p = 0 + 1 = 1$.

Portanto, a solução completa é $y = C_1 \cos x + C_2 \sin x + 1$.

## Precisa primeiro da base homogênea

Sem $y_1, y_2$, sem $W$, sem $u_1, u_2$, o método se apoia na solução homogênea. Onde os dois métodos se aplicam (coeficientes constantes, $g$ amigável) eles concordam; a variação dos parâmetros sozinha sobrevive a $g$ hostis como $\sec x$.
