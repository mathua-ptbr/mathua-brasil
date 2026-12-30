# Grupos Quocientes

**Grupo quociente:** Para $N$ normal em $G$, as classes laterais $G/N$ formam um grupo sob $(aN)(bN) = abN$. A normalidade é o que torna essa multiplicação bem definida; sem ela, o produto depende dos representantes.

## Resolvido: S_3/A_3 tem ordem 2

Quociente de $S_3$ por $A_3$:
1. $|S_3| = 6$ e $|A_3| = 3$, então há exatamente 2 classes laterais: $A_3$ e $(1\,2)A_3$.
2. Um grupo de ordem 2 é forçado: a classe lateral diferente da identidade ao quadrado dá a classe lateral identidade.
3. Logo $S_3/A_3 \cong Z_2$: o quociente registra apenas a paridade.

Assim, o quociente esquece tudo, exceto o invariante que o subgrupo não consegue ver.

## Resolvido: Z_12/{0,4,8} tem ordem 4

Quociente pelo subgrupo de ordem 3:
1. $12 / 3 = 4$ classes laterais: $\{0,4,8\}$, $1 + H$, $2 + H$, $3 + H$.
2. A classe lateral $1 + H$ tem ordem 4: $k + H = H$ exatamente quando $k \in \{0, 4, 8\}$, e 4 é o primeiro acerto positivo.
3. Um gerador cíclico de ordem 4: o quociente é $Z_4$.

Assim, quocientar $Z_{12}$ pela sua parte de ordem 3 deixa a parte de ordem 4 visível.

## Quocientes de Z_n

$Z_n/H$ é cíclico de ordem $n/|H|$: quocientes de grupos cíclicos permanecem cíclicos, com a ordem dividida.
