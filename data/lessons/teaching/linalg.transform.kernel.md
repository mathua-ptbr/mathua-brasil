# Núcleo e imagem

**Núcleo e imagem:** Para uma transformação linear $T: V \to W$, o núcleo é $\{v \in V : T(v) = 0\}$ e a imagem é $\{T(v) : v \in V\}$. O núcleo é um subespaço do domínio, a imagem é um subespaço do contradomínio, e o teorema do posto e da nulidade relaciona suas dimensões.

## O que é levado a zero

O núcleo reúne as direções que a transformação colapsa. Um vetor não nulo no núcleo significa que duas entradas diferentes compartilham a mesma saída, logo a transformação não é injetora. A imagem reúne as saídas que são efetivamente atingidas, então sua dimensão é o posto da transformação.

## Resolvido: dimensão do núcleo pelo posto

1. Tome $A = [[1, 2], [2, 4]]$. A segunda linha é o dobro da primeira, então o posto é 1.
2. O teorema do posto e da nulidade dá nulidade $2 - 1 = 1$: o vetor $(2, -1)$ é levado a zero.
3. Tome $A = [[1, 0, 0], [0, 1, 0]]$ de $\mathbb{R}^3$ em $\mathbb{R}^2$. O posto é 2, então a nulidade é $3 - 2 = 1$: a terceira coordenada é livre.

Assim, a dimensão do núcleo é o número de variáveis livres após o escalonamento, e o posto é o número de pivôs.

## Imagem, posto e injetividade

A imagem de uma transformação matricial é o seu espaço coluna, cuja dimensão é o posto. Uma transformação linear é injetora exatamente quando seu núcleo é o subespaço nulo, pois $T(u) = T(v)$ é o mesmo que $T(u - v) = 0$. Para uma transformação de um espaço de dimensão $n$, o teorema do posto e da nulidade diz que $\dim\ker T + \operatorname{rank} T = n$, então o núcleo mede exatamente quanto do domínio é perdido.
