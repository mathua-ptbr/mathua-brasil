# Comutadores

**Comutador:** $[x, y] = x^{-1}y^{-1}xy$ mede a falha de $x$ e $y$ em comutar: ele é a identidade exatamente quando $xy = yx$. O subgrupo dos comutadores $G'$ é gerado por todos os comutadores.

## Resolvido: S_3' = A_3

Encontre o subgrupo dos comutadores de $S_3$:
1. $S_3/A_3 \cong Z_2$ é abeliano, então todo comutador cai em $A_3$: $S_3' \le A_3$.
2. $A_3$ tem ordem 3 sem subgrupos próprios não triviais, e $S_3'$ é não trivial (por exemplo, $[(1\,2), (1\,3)] = (1\,3\,2) \neq e$).
3. Logo $S_3' = A_3$: o subgrupo dos comutadores tem ordem 3.

Assim, a aplicação sinal faz o trabalho: tudo o que é não abeliano colapsa no núcleo alternado.

## Resolvido: abelianização de F_2

Quociente de $F_2 = \langle a, b\rangle$ pelo seu subgrupo dos comutadores:
1. Forçar $[a,b] = e$ faz $a$ e $b$ comutarem e não impõe nada mais.
2. O quociente é gerado por dois elementos que comutam e têm ordem infinita: $\mathbb Z^2$.
3. Logo $F_2/[F_2,F_2] \cong \mathbb Z^2$: a abelianização conta geradores, posto 2.

Assim, a abelianização esquece a não comutatividade e lembra apenas a contagem de geradores.

## Teste de abelianidade

$G$ é abeliano se e somente se $G' = 1$: subgrupo dos comutadores trivial é exatamente a comutatividade. $A_3$ é abeliano, então $A_3' = 1$ (ordem 1).
