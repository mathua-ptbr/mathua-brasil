# Teorema de Stokes

## Circulação e fluxo do rotacional

O teorema de Stokes iguala a circulação de um campo ao longo de uma curva fechada ao fluxo do seu rotacional através de qualquer superfície delimitada pela curva:

\[\oint_C \mathbf{F} \cdot d\mathbf{r} = \iint_S (\nabla \times \mathbf{F}) \cdot d\mathbf{S}.\]

Ele generaliza o teorema de Green do plano para uma superfície no espaço, e a versão plana é o caso em que a superfície é plana e está no plano \(xy\).

## Uma superfície plana

Para \((ay, bx, 0)\) o rotacional é \((0, 0, b - a)\), uma constante apontando para cima. Sobre um retângulo de lados \(p\) e \(q\) em um plano horizontal o fluxo é \((b-a)pq\), e essa também é a circulação ao longo da fronteira.

Como a resposta não depende de qual superfície é delimitada pela curva, uma superfície irregular pode ser substituída por uma plana, que é a razão usual para recorrer ao teorema.

## Por que a superfície não importa

Duas superfícies com a mesma fronteira delimitam um volume, e o fluxo de um rotacional através da fronteira de qualquer volume fechado é zero -- o teorema da divergência aplicado a um rotacional, e o divergente de um rotacional é identicamente nulo. Os dois fluxos, portanto, coincidem, e é por isso que o enunciado pode deixar a superfície indefinida.
