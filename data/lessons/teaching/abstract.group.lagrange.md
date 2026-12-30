# Teorema de Lagrange

**Teorema de Lagrange:** Para $G$ finito e subgrupo $H$, $|H|$ divide $|G|$. As classes laterais de $H$ particionam $G$ em partes iguais de tamanho $|H|$, então o índice $[G:H] = |G|/|H|$ as conta.

## Resolvido: classes laterais de {0, 3} em Z_6

Particione $Z_6$ pelo subgrupo $\{0, 3\}$:
1. Classe lateral $0 + H = \{0, 3\}$; classe lateral $1 + H = \{1, 4\}$; classe lateral $2 + H = \{2, 5\}$.
2. Três classes laterais, cada uma de tamanho 2, cobrindo todos os 6 elementos sem sobreposição.
3. Logo $[Z_6 : H] = 3$ e $2 \cdot 3 = 6$: a ordem do subgrupo divide a ordem do grupo.

Assim, as classes laterais ladrilham o grupo de maneira uniforme, e a divisibilidade é apenas uma contagem de ladrilhos.

## Resolvido: nenhum subgrupo de ordem 4 em um grupo de ordem 6

Suponha $|G| = 6$ com $H \le G$ de ordem 4:
1. Lagrange força $|H|$ a dividir 6; 4 não divide 6.
2. As classes laterais precisariam ladrilhar 6 elementos com partes de tamanho 4, impossível sem sobreposição.
3. Logo tal $H$ não existe, em nenhum grupo de ordem 6.

Assim, Lagrange descarta subgrupos apenas pela aritmética, antes de qualquer análise estrutural.

## A recíproca falha

A divisibilidade é necessária, não suficiente: $A_4$ tem ordem 12 mas nenhum subgrupo de ordem 6, ainda que 6 divida 12. Lagrange restringe; não constrói.
