# Subgrupos Normais

**Subgrupo normal:** $N \le G$ é normal se $gNg^{-1} = N$ para todo $g$: a conjugação nunca sai do conjunto. A normalidade é exatamente o que os quocientes exigem; apenas subgrupos normais admitem uma multiplicação de classes laterais bem definida.

## Resolvido: A_3 é normal em S_3

Verifique que a conjugação permanece dentro de $A_3 = \{e, (1\,2\,3), (1\,3\,2)\}$:
1. Conjugar um 3-ciclo por qualquer permutação resulta em um 3-ciclo (a conjugação preserva o tipo de ciclo).
2. Ambos os 3-ciclos já estão em $A_3$, e $geg^{-1} = e$.
3. Logo $gA_3g^{-1} = A_3$ para todo $g$: normal. (Índice 2 sempre força isso.)

Assim, a normalidade pode decorrer de um argumento de contagem em vez de verificar cada conjugado.

## Resolvido: {e, (1 2)} não é normal em S_3

Conjugue $(1\,2)$ por $(1\,3)$:
1. Acompanhe 2 através de $(1\,3)(1\,2)(1\,3)$, da direita para a esquerda: $(1\,3)$ fixa 2, $(1\,2)$ envia $2 \to 1$, $(1\,3)$ envia $1 \to 3$. Então $2 \to 3$; de modo análogo, $3 \to 2$. O conjugado é $(2\,3)$.
2. $(2\,3)$ não está em $\{e, (1\,2)\}$: a conjugação escapou do conjunto.
3. Logo o subgrupo não é normal e, de fato, $S_3/\{e,(1\,2)\}$ não tem estrutura de grupo.

Assim, um único conjugado que escapa destrói a normalidade e, com ela, qualquer esperança de formar o quociente.

## Atalho para grupos abelianos

Todo subgrupo de um grupo abeliano é normal, pois $ghg^{-1} = h$ sempre. Os grupos não abelianos são onde a normalidade se torna uma questão de fato.
