# Séries de Composição

**Série de composição:** Uma série de composição de um grupo $G$ é uma cadeia $\{e\} = G_0 \triangleleft G_1 \triangleleft \cdots \triangleleft G_n = G$ na qual cada quociente $G_{i+1}/G_i$ é simples. Esses quocientes são os fatores de composição, e $n$ é o comprimento.

## Refinando uma cadeia de subgrupos até que os fatores sejam simples

Comece com uma série normal. Sempre que algum $G_{i+1}/G_i$ não for simples, ele tem um subgrupo normal próprio não trivial, e o teorema da correspondência o eleva a um subgrupo estritamente entre $G_i$ e $G_{i+1}$. Insira esse subgrupo e repita. Para um grupo finito o processo termina, logo todo grupo finito tem uma série de composição.

## Resolvido: os fatores de composição de Z_12

Refine a fatoração $12 = 2 \cdot 2 \cdot 3$.

1. Construa $\{0\} \triangleleft \langle 6 \rangle \triangleleft \langle 3 \rangle \triangleleft Z_{12}$, usando os subgrupos de ordens 2, 4 e 12.
2. Os quocientes $\langle 6 \rangle/\{0\}$, $\langle 3 \rangle/\langle 6 \rangle$ e $Z_{12}/\langle 3 \rangle$ são $Z_2$, $Z_2$ e $Z_3$.
3. Cada um é simples, logo o comprimento é 3 e os fatores são $Z_2, Z_2, Z_3$.

## Jordan-Hölder e grupos solúveis

O teorema de Jordan-Hölder diz que duas séries de composição quaisquer do mesmo grupo finito têm o mesmo multiconjunto de fatores de composição, logo os fatores são invariantes ainda que a série não precise ser única. Um grupo é solúvel exatamente quando todos os seus fatores de composição são cíclicos de ordem prima, pois um grupo abeliano simples deve ser cíclico de ordem prima.
