# Divergente

## As derivadas parciais diagonais

O divergente de um campo \((P, Q)\) é

\[\frac{\partial P}{\partial x} + \frac{\partial Q}{\partial y}.\]

Ele é o traço da matriz das derivadas parciais, em que o rotacional escalar é a sua parte antissimétrica, e os dois compartilham as mesmas quatro derivadas.

Em três dimensões, a definição acrescenta a terceira entrada diagonal, de modo que, para \(\mathbf{F}=(P,Q,R)\),

\[\operatorname{div}\mathbf{F} = \frac{\partial P}{\partial x} + \frac{\partial Q}{\partial y} + \frac{\partial R}{\partial z} = \operatorname{tr} J_{\mathbf{F}}.\]

A leitura pelo traço explica por que o divergente é invariante sob rotações dos eixos coordenados: o traço de uma matriz é, então uma fórmula construída a partir dele não depende de quais direções foram chamadas de \(x\) e \(y\). As componentes do rotacional são as diferenças fora da diagonal, que não são invariantes individualmente, mas formam um vetor que se transforma corretamente.

Um exemplo calculado fixa a mecânica. Para \(\mathbf{F}(x,y)=(x^{2},\,xy)\),

\[\operatorname{div}\mathbf{F} = \frac{\partial}{\partial x}x^{2} + \frac{\partial}{\partial y}xy = 2x + x = 3x,\]

de modo que o campo se espalha à direita do eixo \(y\) e se contrai à esquerda, e ao longo do próprio eixo os dois efeitos se cancelam exatamente.

O operador tem um significado que a fórmula apenas resume. Tome um pequeno quadrado em torno de um ponto, deixe o campo carregar suas arestas por um instante e meça quanto de área o quadrado ganha: a taxa de ganho por unidade de área é o divergente. É por isso que o divergente de um campo de velocidades é a taxa com que um fluido se expande, e por isso ele aparece multiplicado pela densidade na equação da continuidade; o divergente é a forma diferencial de uma lei de conservação, com a integral de fluxo da próxima seção como sua forma integral.

## Fontes e sumidouros

Um divergente positivo diz que o campo se espalha a partir de um ponto, de modo que o ponto age como uma fonte; um negativo diz que o campo converge para ele. Para \(\mathbf{F} = (x, y)\) o divergente é \(1 + 1 = 2\) em toda parte, que é o campo irradiando uniformemente a partir da origem.

Um campo pode ter rotacional nulo e divergente não nulo, ou o contrário, de modo que os dois operadores carregam informações independentes.

O campo radial tem um correspondente com o mesmo divergente e uma forma diferente. \(\mathbf{F}(x,y)=(2x,\,0)\) também tem divergente 2, mas ele estica apenas horizontalmente, e sua figura não se parece em nada com a do campo radial. O divergente não vê a diferença, porque ele mede a expansão *líquida* de uma pequena região em vez do movimento ao longo de qualquer direção particular: uma região esticada horizontalmente e comprimida verticalmente tem divergente nulo apesar de se mover em ambas as direções, e é por isso que um escoamento de cisalhamento é incompressível.

Divergente nulo tem nome próprio: um campo com \(\operatorname{div}\mathbf{F}=0\) é livre de divergente, ou solenoidal, e seu escoamento é incompressível. O campo de rotação \(\mathbf{F}(x,y)=(-y,\,x)\) é o exemplo padrão. Seu divergente é \(-1+1=0\) em toda parte, de modo que ele não cria nem destrói, enquanto o campo claramente se move em todos os pontos exceto na origem; incompressível não é o mesmo que estacionário.

A identidade que liga os dois operadores é

\[\nabla\cdot(\nabla\times\mathbf{G}) = 0\]

para qualquer campo \(\mathbf{G}\) duas vezes diferenciável. O divergente de um rotacional se anula porque cada termo nele é a diferença de duas derivadas parciais mistas de segunda ordem da mesma componente, e as derivadas parciais mistas comutam. A afirmação recíproca, de que um campo livre de divergente em uma região simplesmente conexa é um rotacional, é a metade mais difícil, e é a que precisa da topologia da região.

## Divergente versus rotacional

O divergente mede a variação de área de uma pequena região enquanto ela é carregada pelo campo, e o rotacional mede sua rotação. Um escoamento incompressível tem divergente nulo, e um irrotacional tem rotacional nulo, e é por isso que o par aparece junto em toda teoria física de campos.

Os dois são as partes simétrica e antissimétrica da mesma matriz de derivadas, e essa decomposição é a razão pela qual um campo geral é descrito por ambos. A matriz das derivadas parciais de \(\mathbf{F}=(P,Q)\) é

\[J = \begin{pmatrix}P_{x}&P_{y}\\Q_{x}&Q_{y}\end{pmatrix},\]

cujo traço \(P_{x}+Q_{y}\) é o divergente e cuja parte antissimétrica fora da diagonal \(Q_{x}-P_{y}\) é o rotacional escalar. A parte simétrica restante fora da diagonal, \(P_{y}+Q_{x}\), é um cisalhamento que nenhum dos dois operadores reporta, a razão pela qual dois campos diferentes podem coincidir tanto no divergente quanto no rotacional.

O teorema de Helmholtz é a afirmação de que essa quantidade de dados determina o campo: em uma região adequada, um campo fica determinado por seu divergente, seu rotacional e seu comportamento na fronteira. A eletrostática e a magnetostática são esse teorema aplicado duas vezes. \(\operatorname{div}\mathbf{E}=\rho/\varepsilon_{0}\) faz da carga a fonte do campo elétrico, \(\nabla\times\mathbf{E}=0\) diz que o campo eletrostático é irrotacional, e o campo magnético inverte o padrão: ele é livre de divergente, e seu rotacional é a corrente.

O exemplo misto que vale a pena lembrar é o campo de uma carga puntual, \(\mathbf{F}=\mathbf{r}/r^{3}\). Ele é livre de rotacional em toda parte e livre de divergente em toda parte exceto na origem, mas seu fluxo através de qualquer superfície fechada em torno da origem é o mesmo número positivo. O divergente integra-se a um total não nulo enquanto se anula em todos os pontos em que está definido, o que é a versão finita da função delta, e é por isso que os teoremas integrais são enunciados com o ponto removido.
