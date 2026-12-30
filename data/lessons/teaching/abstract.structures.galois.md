# Correspondência de Galois

**Correspondência de Galois:** Para uma extensão de Galois $K/k$ com grupo $G$, os corpos intermediários correspondem aos subgrupos de $G$ por meio de uma bijeção que inverte a ordem: corpo maior, grupo menor. Os graus correspondem aos índices: $[K^H : k] = |G|/|H|$.

## Resolvido: subcorpos do corpo de decomposição de x^3 - 2

Relacione os corpos aos subgrupos de $S_3$:
1. $S_3$ tem subgrupos: três de ordem 2 (cada um gerado por uma transposição), um de ordem 3 ($A_3$), além de 1 e $S_3$.
2. Os subgrupos de ordem 2 fixam os subcorpos cúbicos $\mathbb Q(\sqrt[3]{2})$, $\mathbb Q(\omega\sqrt[3]{2})$, $\mathbb Q(\omega^2\sqrt[3]{2})$; $A_3$ fixa o quadrático $\mathbb Q(\omega)$.
3. Assim, o corpo de grau 6 tem exatamente três corpos intermediários cúbicos e um quadrático, lidos diretamente do reticulado de subgrupos.

Portanto, a correspondência converte a busca por corpos em uma listagem de subgrupos.

## Resolvido: graus dos corpos fixos

Para $|G| = 6$ e $|H| = 2$:
1. $[K^H : k] = |G|/|H| = 6/2 = 3$.
2. O corpo fixo de um subgrupo de transposição é cúbico, coincidindo com os três corpos cúbicos acima.
3. Assim, os índices calculam os graus sem nenhuma aritmética de corpos.

Portanto, o dicionário funciona nos dois sentidos: os subgrupos fornecem corpos com graus previsíveis.

## Vínculo com a solubilidade

Um polinômio é solúvel por radicais exatamente quando seu grupo de Galois é solúvel: $x^3 - 2$ (grupo $S_3$, solúvel) sim; quínticas genéricas ($S_5$) não.
