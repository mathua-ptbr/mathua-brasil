# Fibrados

Um fibrado é um espaço que se parece localmente com um produto, mas pode torcer
globalmente. Ele consiste em um espaço total \(E\), uma base \(B\), uma fibra \(F\) e
uma projeção \(\pi: E \to B\) tal que todo \(x \in B\) tem uma vizinhança
\(U\) com \(\pi^{-1}(U)\) homeomorfo a \(U \times F\) por meio de um
homeomorfismo que preserva fibras (uma **trivialização local**).

## Trivialidade Local e Seções

A trivialidade local significa: aproxime o zoom em qualquer ponto da base e o fibrado é apenas um
produto. Uma **seção** é uma aplicação contínua \(s: B \to E\) com
\(\pi \circ s = \mathrm{id}_B\): uma escolha contínua de um ponto por fibra.
O cilindro \(S^1 \times [0,1]\) sobre \(S^1\) admite seções (escolha uma altura
constante). Se as seções existem globalmente é uma primeira medida da torção.

Um espaço de recobrimento é o caso especial de fibra discreta.

## Fibrados Vetoriais e Torção

Um **fibrado vetorial** tem fibras que são espaços vetoriais com aplicações de transição
lineares; o fibrado tangente \(TM\) de uma variedade associa a cada ponto seu espaço tangente.
A fita de Möbius é o fibrado de retas não trivial sobre \(S^1\): localmente um
intervalo vezes um arco, globalmente com uma meia-torção, e não admite nenhuma
seção que não se anule em ponto algum. A torção é visível nos dados de transição, não em qualquer
trivialização isolada.

## Colagem e a Fibrilação de Hopf

Os fibrados sobre esferas são construídos por **colagem**: cole fibrados triviais sobre os
dois hemisférios ao longo do equador com uma aplicação de transição
\(S^{n-1} \to G\) no grupo de estrutura. A fita de Möbius são dois fibrados triviais
de intervalos sobre semicírculos colados com uma inversão em um arco de sobreposição.

O exemplo de destaque é a **fibrilação de Hopf** \(\pi: S^3 \to S^2\) com fibras que são círculos:
escreva \(S^3 \subset \mathbb{C}^2\) como pares \((z_1, z_2)\) com
\(|z_1|^2 + |z_2|^2 = 1\) e envie \((z_1, z_2)\) para a razão \(z_1/z_2\) em
\(\mathbb{CP}^1 \cong S^2\). Cada fibra é um círculo, quaisquer duas fibras se enlaçam uma vez,
e o fibrado é não trivial: \(S^3\) não é \(S^2 \times S^1\).
