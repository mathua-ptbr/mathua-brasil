# Corpos Finitos

**Corpo finito:** Um corpo com uma quantidade finita de elementos. Corpos finitos existem exatamente para ordens que são potências de primos $p^n$, um (a menos de isomorfismo) por potência de primo, escrito $\mathbb F_{p^n}$ ou $GF(p^n)$.

## Resolvido: F_4 existe, corpos de ordem 6 não existem

Teste ordens pequenas:
1. 4 = $2^2$ é uma potência de primo: $\mathbb F_4 = \mathbb F_2[x]/(x^2+x+1)$ existe.
2. 6 não é uma potência de primo: nenhum corpo tem 6 elementos (o grupo aditivo seria $Z_6$, cujos elementos não invertíveis violam os axiomas de corpo).
3. Portanto, a existência é puramente aritmética sobre a ordem: potência de primo ou nada.

Assim, a classificação começa como um filtro: verifique a ordem primeiro.

## Resolvido: F_4^× tem ordem 3

Conte o grupo multiplicativo:
1. $\mathbb F_4$ tem 4 elementos; removendo o 0, restam 3.
2. Os elementos não nulos formam um grupo cíclico: algum elemento elevado ao cubo dá 1 pela primeira vez.
3. Portanto, $|\mathbb F_4^\times| = 3$ e, em geral, $|\mathbb F_{p^n}^\times| = p^n - 1$, sempre cíclico.

Assim, os grupos de unidades de corpos finitos são tão simples quanto possível: cíclicos, de ordem uma unidade a menos.

## Frobenius

$x \mapsto x^p$ é um automorfismo de $\mathbb F_{p^n}$: o grupo de Galois $\mathrm{Gal}(\mathbb F_{p^n}/\mathbb F_p)$ é cíclico, gerado pelo Frobenius, de ordem $n$.
