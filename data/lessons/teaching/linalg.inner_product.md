# Produto Interno

**Produto interno:** Uma forma bilinear simétrica positiva definida $\langle u, v\rangle$: linear em cada argumento, $\langle u, v\rangle = \langle v, u\rangle$, e $\langle u, u\rangle \ge 0$ com igualdade apenas para $u = 0$. Ele transforma um espaço vetorial em uma geometria com comprimentos e ângulos.

## Resolvido: (1,2)·(3,4) = 11

Calcule o produto escalar:
1. Multiplique componente a componente: $1 \cdot 3 = 3$ e $2 \cdot 4 = 8$.
2. Some: $3 + 8 = 11$.
3. Logo $(1,2)\cdot(3,4) = 11$ e $\|(3,4)\| = 5$, pois $\sqrt{9+16} = 5$.

Assim, o produto escalar é multiplicar e depois somar; a norma é a sua raiz quadrada em $u = v$.

## Resolvido: produto interno ponderado em R^2

Teste $\langle u,v\rangle = 2u_1v_1 + u_2v_2$:
1. Bilinear e simétrico: evidente pela fórmula.
2. Positivo definido: $2u_1^2 + u_2^2 \ge 0$, nulo apenas em $u = 0$.
3. Portanto é um produto interno; pesos positivos preservam a definitude.

Assim, pesos são permitidos desde que todo peso permaneça positivo; um peso nulo ou negativo quebra a propriedade.

## Cauchy-Schwarz

$|\langle u,v\rangle| \le \|u\|\cdot\|v\|$: o ângulo entre vetores tem cosseno em $[-1, 1]$. Todo espaço com produto interno herda essa limitação.
