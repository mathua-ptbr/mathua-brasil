# Grupos de Galois de Polinômios

**Grupo de Galois de um polinômio:** O grupo de Galois de seu corpo de decomposição sobre o corpo base: permutações das raízes que preservam todas as relações algébricas. Ele codifica exatamente quanta simetria as raízes carregam.

## Resolvido: x^2 - 2 dá Z_2

Encontre $\mathrm{Gal}$ de $x^2 - 2$ sobre $\mathbb Q$:
1. O corpo de decomposição é $\mathbb Q(\sqrt2)$, grau 2.
2. Os automorfismos ficam determinados pela imagem de $\sqrt2$: $\sqrt2 \mapsto \pm\sqrt2$, duas escolhas.
3. Logo o grupo de Galois tem ordem 2: $Z_2$.

Assim, para uma única quadrática, o grupo de Galois apenas troca o sinal da raiz.

## Resolvido: x^3 - 2 dá S_3

Encontre o grupo de Galois de $x^3 - 2$ sobre $\mathbb Q$:
1. Raízes: $\sqrt[3]{2}$, $\omega\sqrt[3]{2}$, $\omega^2\sqrt[3]{2}$; adjuntar uma raiz real deixa de fora o par complexo.
2. O corpo de decomposição precisa de $\sqrt[3]{2}$ e $\omega$: grau $3 \cdot 2 = 6$.
3. O grupo permuta 3 raízes fielmente, com uma transposição (conjugação complexa) e um 3-ciclo presentes: $S_3$, ordem 6.

Assim, grau 6 mais uma transposição mais um 3-ciclo força o grupo simétrico completo.

## Discriminantes detectam A_n

Discriminante quadrado coloca o grupo de Galois dentro de $A_n$: a paridade das permutações das raízes torna-se visível nos coeficientes. Quínticas genéricas caem em $S_5$, a origem da insolubilidade.
