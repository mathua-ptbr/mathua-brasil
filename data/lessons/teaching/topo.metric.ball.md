# Bolas Abertas

**Bola aberta:** Em um espaço métrico $(X, d)$, a bola aberta de raio $r > 0$ em torno de $x$ é $B(x, r) = \{y \in X : d(x, y) < r\}$. A desigualdade estrita é o que torna a bola aberta em vez de fechada.

## Primeiro a distância, depois a bola

A bola é definida pela métrica, então duas métricas no mesmo conjunto produzem bolas diferentes e conjuntos abertos diferentes. Em $\mathbb{R}$ a bola $B(3, 2)$ é o intervalo $(1, 5)$, enquanto em $\mathbb{R}^2$ a bola de raio 5 em torno da origem é o disco $x^2 + y^2 < 25$.

## Resolvido: bolas na reta e no plano

1. Em $\mathbb{R}$, $d(0, 3) = 3$, então 3 está na fronteira de $B(0, 3)$ e não pertence à bola aberta.
2. Em $\mathbb{R}^2$, $d((0,0), (3,4)) = \sqrt{9 + 16} = 5$, então $(3,4)$ está na fronteira de $B((0,0), 5)$.
3. Em $\mathbb{R}$ com a métrica usual, a bola de raio 2 centrada em 3 é $(1, 5)$: o extremo inferior é 1 e o extremo superior é 5.

## Por que as bolas geram a topologia

Um conjunto $U$ é aberto exatamente quando todo ponto de $U$ tem uma bola em torno de si que permanece dentro de $U$. Isso é o mesmo que dizer que $U$ é uma união de bolas: tome uma bola em cada ponto, pequena o suficiente para caber. É por isso que a coleção de todas as bolas é uma base para a topologia métrica.
