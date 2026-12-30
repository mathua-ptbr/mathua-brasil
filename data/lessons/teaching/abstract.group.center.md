# Centro de um Grupo

**Centro:** O centro $Z(G)$ é o conjunto dos elementos de $G$ que comutam com todos os elementos: $Z(G) = \{g \in G : gx = xg \text{ para todo } x \in G\}$.

## O conjunto dos elementos que comutam com tudo

Ser central é uma condição de um elemento em relação ao grupo inteiro: $g$ é central exatamente quando $gx = xg$ vale para todo $x$. O elemento neutro é sempre central, e um grupo é abeliano exatamente quando $Z(G) = G$. Um grupo não abeliano com $Z(G) = \{e\}$ é chamado de sem centro, e esse é o caso típico.

## Resolvido: o centro de D_4

O grupo diedral $D_4$ tem as rotações $e, r, r^2, r^3$ e as reflexões $s, sr, sr^2, sr^3$.

1. A meia-volta $r^2$ comuta com todas as rotações e com todas as reflexões, logo $r^2 \in Z(D_4)$.
2. Uma reflexão $s$ não comuta com $r$, pois $sr = r^{-1}s \neq rs$.
3. As rotações $r$ e $r^3$ também não comutam com $s$.

Assim, $Z(D_4) = \{e, r^2\}$ tem ordem 2, embora $D_4$ tenha ordem 8.

## O centro é normal

Para quaisquer $g$ e qualquer $z \in Z(G)$, $gzg^{-1} = zgg^{-1} = z$, então a conjugação fixa todo elemento central. Portanto, $Z(G)$ é um subgrupo normal. O quociente $G/Z(G)$ mede o quão longe $G$ está de ser abeliano: ele é trivial exatamente quando $G$ é abeliano, e é o grupo ao qual os automorfismos internos são isomorfos.
