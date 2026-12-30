# Noções Básicas de Teoria dos Nós

**Nó:** Um mergulho de $S^1$ em $\mathbb{R}^3$ (ou $S^3$). O nó trivial delimita um disco; o trevo com 3 cruzamentos é o nó não trivial mais simples; o grupo do nó $\pi_1$ do complemento é um invariante de nó.

## Resolvido: o trevo é um nó de fato

Mostre que o trevo $T$ não é o nó trivial:

1. Conte os cruzamentos no diagrama padrão: 3, mínimo entre todos os diagramas de $T$.
2. O nó trivial tem um diagrama com 0 cruzamentos, e o número de cruzamentos é um invariante de nó.
3. Como 3 difere de 0, $T$ não pode ser deformado no nó trivial.

Assim, o número de cruzamentos já separa o trevo do nó trivial: o invariante mais simples faz um trabalho real.

## Resolvido: o grupo do nó

Calcule o invariante para o nó trivial versus o trevo:

1. O complemento do nó trivial se retrai por deformação a um toro sólido, então seu grupo é $\mathbb{Z}$.
2. O complemento do trevo tem grupo com apresentação $\langle x,y\mid x^2=y^3\rangle$, não abeliano.
3. Não abeliano difere de $\mathbb{Z}$, confirmando que o trevo é um nó de fato, independentemente dos diagramas.

Assim, o grupo do nó enxerga a condição de ser nó algebricamente: $\mathbb{Z}$ abeliano para o nó trivial, não abeliano para o trevo.

## Resolvido: polinômios distinguem

Distinga o trevo do nó oito:

1. O trevo é $3_1$ (3 cruzamentos); o nó oito é $4_1$ (4 cruzamentos).
2. Seus polinômios de Jones diferem: o do trevo é não trivialmente assimétrico, enquanto o do nó oito é simétrico.
3. Gordon-Luecke acrescenta o remate: o complemento (e, portanto, seu grupo) determina o nó completamente.

Assim, os invariantes se acumulam: números de cruzamentos, polinômios de Jones e, por fim, o complemento inteiro classificam os nós.
