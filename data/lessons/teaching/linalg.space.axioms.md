# Espaços Vetoriais e Seus Axiomas

**Espaço vetorial:** Um conjunto $V$ sobre um corpo $F$ com uma adição e uma multiplicação por escalar, satisfazendo fechamento, associatividade, comutatividade, um elemento neutro da adição, inversos aditivos e as leis de compatibilidade e distributividade. Os axiomas são aquilo que toda demonstração em álgebra linear tem permissão de usar.

## Um conjunto, duas operações, oito regras

A adição torna $V$ um grupo abeliano: é fechada, associativa e comutativa, possui um vetor nulo e todo vetor tem um oposto. A multiplicação por escalar acrescenta a ação do corpo: $1v = v$, $(ab)v = a(bv)$ e as duas leis distributivas $a(u+v) = au + av$ e $(a+b)v = av + bv$. Nada mais é suposto, e é por isso que a mesma teoria abrange setas, polinômios, matrizes e funções.

## Resolvido: verificando um espaço candidato

1. Tome o conjunto dos polinômios de grau no máximo 2 com coeficientes reais.
2. Somar dois desses polinômios e multiplicar por um escalar real permanece dentro do grau no máximo 2, logo o conjunto é fechado.
3. O polinômio nulo, os opostos e as leis distributivas são herdados da álgebra usual dos polinômios, portanto o conjunto é um espaço vetorial.

O conjunto dos vetores $(x,y)$ no plano com $x \ge 0$ e $y \ge 0$ falha: não é fechado sob multiplicação por $-1$.

## Por que os axiomas importam

Todo teorema posterior da matéria é demonstrado apenas a partir dos axiomas, de modo que um resultado sobre $\mathbb{R}^n$ vale automaticamente para espaços de polinômios e espaços de funções. Quando um conjunto candidato falha em um axioma, essa única falha já basta para desqualificá-lo, e a falha costuma aparecer como um elemento nulo ausente, um oposto ausente ou um fechamento que não se verifica.
