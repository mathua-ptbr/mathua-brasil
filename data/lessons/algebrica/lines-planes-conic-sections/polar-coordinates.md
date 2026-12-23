> Conteúdo adaptado de [Algebrica](https://algebrica.org/polar-coordinates/), CC BY-NC 4.0

## Descrição radial–angular de um ponto

O sistema de coordenadas cartesianas descreve um ponto do plano projetando-o sobre dois eixos perpendiculares. Essa representação privilegia as direções horizontal e vertical. Há situações, no entanto, em que a distância a um ponto fixo e a direção em relação a uma semirreta fixa são descritores geométricos mais naturais. Isso leva ao sistema de coordenadas polares. Fixe no plano:

  * Um ponto \( O \), chamado de polo.
  * Uma semirreta de referência com origem em \( O \), chamada de eixo polar.
  * Uma orientação anti-horária.


Todo ponto \( Q \neq O \) determina uma distância ao polo \(\rho = |OQ|\) e um ângulo orientado \( \theta \) entre o eixo polar e a semirreta \( OQ \). O par ordenado \((\rho, \theta)\) é chamado de sistema de coordenadas polares de \( Q \). A primeira componente \( \rho \) é chamada de raio [vetor](<../vectors/>), e a segunda componente \( \theta \) é chamada de anomalia.

![Coordenadas polares.](/diagrams/algebrica/polar-coordinates-1-1.png)

Sejam \( (x,y) \) as coordenadas cartesianas de \( Q \), e \( (\rho,\theta) \) suas coordenadas polares. Considere o [triângulo retângulo](<../right-triangle-trigonometry/>) formado pela origem \( O \), pelo ponto \( Q \) e por sua projeção sobre o eixo \( x \). A hipotenusa é o segmento \( OQ \) de comprimento \( \rho \), e o ângulo na origem é \( \theta \). Decompondo esse segmento em suas componentes horizontal e vertical, obtemos:

\[\begin{align} x &= \rho \cos\theta \\\\[6pt] y &= \rho \sin\theta \end{align} \]

O ponto é, assim, reconstruído projetando o segmento de comprimento \( \rho \), inclinado de um ângulo \( \theta \) em relação ao eixo polar, sobre cada eixo coordenado, sucessivamente. Reciprocamente, partindo da descrição cartesiana de \( Q \), a coordenada radial decorre diretamente do [teorema de Pitágoras](<../pythagorean-theorem/>) aplicado ao mesmo triângulo retângulo:

\[\rho = \sqrt{x^2 + y^2} \]

A grandeza \( \rho \) mede, portanto, a distância euclidiana do ponto à origem, independentemente da direção pela qual ele é alcançado.

## Determinação do ângulo \(\theta\)

Dadas as coordenadas cartesianas de um ponto, recuperar a coordenada radial \( \rho \) é simples. Recuperar a coordenada angular \( \theta \) exige mais cuidado, porque as funções trigonométricas envolvidas não são injetoras no círculo completo e a abordagem ingênua pela tangente conduz a uma ambiguidade que precisa ser resolvida geometricamente. Se \( x \neq 0 \), podemos dividir a segunda fórmula de transformação pela primeira:

\[\frac{y}{x} = \frac{\rho \sin\theta}{\rho \cos\theta} \]

Como \( \rho > 0 \), o fator \( \rho \) se cancela:

\[\frac{y}{x} = \frac{\sin\theta}{\cos\theta} \]

Pela definição da [função tangente](<../tangent-function/>), obtemos:

\[\tan\theta = \frac{y}{x} \]

No entanto, essa equação sozinha não determina \( \theta \) de modo único, pois:

\[\tan\theta = \tan(\theta + \pi) \]

O ângulo correto deve ser escolhido de acordo com o quadrante em que o ponto se encontra. Na prática, \( \theta \) é o ângulo que satisfaz:

\[\cos\theta = \frac{x}{\rho} \qquad \sin\theta = \frac{y}{\rho} \]

Essas duas condições, juntas, determinam \( \theta \) de modo inequívoco, pois os sinais de \( \cos\theta \) e \( \sin\theta \) identificam o quadrante, resolvendo a ambiguidade deixada em aberto pela tangente isoladamente.

Se \( Q = O \), então \(\rho = 0\). Nesse caso, a coordenada angular torna-se irrelevante. Toda semirreta com origem no polo passa pela origem, de modo que o ângulo não carrega significado geométrico. Assim, a origem é representada por

\[O = (0, \theta) \quad \forall \, \theta \]

Isso reflete uma característica estrutural do sistema: a informação angular colapsa quando a distância radial se anula.

## Não unicidade da representação polar

As coordenadas polares são, por natureza, não únicas. Para todo inteiro \( k \), temos:

\[(\rho,\theta) = (\rho,\theta + 2\pi k) \]

Além disso, o mesmo ponto geométrico também pode ser representado mudando o sinal da coordenada radial e, simultaneamente, somando \( \pi \) à coordenada angular. De fato, inverter a direção do segmento radial e girá-lo de meia volta deixa o ponto final inalterado. Assim, obtemos:

\[(\rho,\theta) = (-\rho, \theta + \pi) \]

Portanto, infinitos pares representam o mesmo ponto geométrico. Para obter uma representação canônica, costuma-se impor:

\[\rho \ge 0, \qquad \theta \in [0,2\pi) \]

Essa não unicidade reflete a simetria de rotação do plano: os ângulos são periódicos e as direções podem ser percorridas em orientações opostas.

## Exemplo 1

Para consolidar o procedimento descrito acima, realizamos uma conversão completa de coordenadas cartesianas para polares. O ponto escolhido está no segundo quadrante, que é justamente onde a ambiguidade da tangente se torna relevante e precisa ser resolvida explicitamente. Considere o ponto:

\[(x,y) = (-3,\ \sqrt{3}) \]

Começamos calculando a coordenada radial. Aplicando a relação pitagórica, temos:

\[\rho = \sqrt{(-3)^2 + (\sqrt{3})^2} = \sqrt{9 + 3} = 2\sqrt{3} \]

Passamos então à coordenada angular. A tangente de \( \theta \) é dada por:

\[\tan\theta = \frac{\sqrt{3}}{-3} = -\frac{\sqrt{3}}{3} \]

Como observado na seção anterior, essa [equação](<../equations/>) admite duas soluções em \( [0, 2\pi) \), que diferem por \( \pi \). Para selecionar a correta, observamos que o ponto tem \( x < 0 \) e \( y > 0 \), o que o coloca no segundo quadrante. O ângulo compatível com esse quadrante é:

\[\theta = \frac{5\pi}{6} \]

Pode-se verificar isso diretamente:

\[\cos\frac{5\pi}{6} = -\frac{\sqrt{3}}{2} < 0 \] \[\sin\frac{5\pi}{6} = \frac{1}{2} > 0 \]

o que corresponde aos sinais de \( x \) e \( y \), respectivamente.

Portanto, uma representação polar do ponto é:

\[\left(2\sqrt{3},\ \frac{5\pi}{6}\right) \]

## Exemplo 2

A conversão na direção oposta, de coordenadas polares para cartesianas, é mais direta, pois não exige análise de quadrante. Escolhemos um ponto cuja forma polar é simples, mas cuja forma cartesiana não é óbvia à primeira vista, de modo que vale a pena realizar o cálculo por completo. Considere, por exemplo, o ponto dado em coordenadas polares por:

\[\left(\sqrt{6},\ \frac{7\pi}{4}\right)\]

O ângulo \( \frac{7\pi}{4} \) está no quarto quadrante, pouco antes de uma volta completa. Aplicamos diretamente as fórmulas de transformação:

\[x = \rho\cos\theta = \sqrt{6}\cdot\cos\frac{7\pi}{4} \]

Lembrando que \( \cos\frac{7\pi}{4} = \frac{\sqrt{2}}{2} \), obtemos:

\[x = \sqrt{6}\cdot\frac{\sqrt{2}}{2} = \frac{\sqrt{12}}{2} = \frac{2\sqrt{3}}{2} = \sqrt{3} \]

Para a componente vertical, temos:

\[y = \rho\sin\theta = \sqrt{6}\cdot\sin\frac{7\pi}{4} \]

Como \( \sin\dfrac{7\pi}{4} = -\dfrac{\sqrt{2}}{2} \), o mesmo cálculo fornece:

\[y = \sqrt{6}\cdot\left(-\frac{\sqrt{2}}{2}\right) = -\sqrt{3} \]

###### O ângulo \( \frac{7\pi}{4} \) está no quarto quadrante e pode ser escrito como \( 2\pi - \frac{\pi}{4} \). Como a função seno é negativa no quarto quadrante e tem o mesmo valor absoluto que o ângulo de referência \( \frac{\pi}{4} \), obtemos \(\sin\left(\frac{7\pi}{4}\right) = -\frac{\sqrt{2}}{2}.\)

A representação cartesiana do ponto é, portanto:

\[(x, y) = \left(\sqrt{3},\ -\sqrt{3}\right). \]

## Representação canônica e bijetividade

A não unicidade das coordenadas polares sugere uma pergunta natural: embora muitos pares \( (\rho, \theta) \) possam representar o mesmo ponto, podemos escolher um único representante preferencial? Isso é de fato possível, desde que restrinjamos o intervalo das coordenadas de maneira adequada.

Consideremos a correspondência \( f \) que associa a cada ponto \( Q \neq O \) o par \( (\rho, \theta) \) que satisfaz:

\[\rho > 0, \qquad \theta \in [0, 2\pi) \]

Com essas restrições, cada ponto do plano perfurado \( \mathbb{R}^2 \setminus {O} \) determina exatamente um desses pares e, reciprocamente, cada par admissível determina exatamente um ponto. Em outras palavras, \( f \) estabelece uma bijeção entre o plano perfurado e a faixa semiaberta \( (0,+\infty) \times [0,2\pi) \).

Para ver por que a injetividade vale, tomemos dois pontos distintos \( Q \) e \( Q' \), nenhum deles igual a \( O \). Cada um determina uma única semirreta com origem no polo.

  * Se essas semirretas são diferentes, então formam ângulos diferentes com o eixo polar, de modo que as coordenadas angulares correspondentes devem diferir.
  * Se, ao contrário, os dois pontos estão sobre a mesma semirreta, então devem estar a distâncias diferentes do polo e, portanto, suas coordenadas radiais são diferentes. Em qualquer das situações, os pares associados não podem coincidir.


A implicação recíproca é obtida simplesmente invertendo a construção. Dado qualquer par \( (\rho, \theta) \) com \( \rho > 0 \) e \( \theta \in [0,2\pi) \), consideramos a semirreta que forma ângulo \( \theta \) com o eixo polar e marcamos sobre ela o ponto à distância \( \rho \) do polo. Isso produz um único ponto \( Q \neq O \) e, por construção, ele é levado de volta ao par original. Nenhuma outra ambiguidade aparece quando se exige que \( \rho \) seja estritamente positivo.


A origem deve ser tratada separadamente. Quando \( \rho = 0 \), toda semirreta com origem no polo passa pelo mesmo ponto. Incluir a origem no domínio quebraria, portanto, a injetividade. Por essa razão, costuma-se escrever suas coordenadas como \( (0,\theta) \) para um \( \theta \) arbitrário, entendendo que a componente angular não carrega informação geométrica nesse caso degenerado.

## Coordenadas polares no espaço

A ideia das coordenadas polares se estende naturalmente ao espaço tridimensional, introduzindo uma distância radial e dois parâmetros angulares. Seja \( O \) a origem de um sistema de referência cartesiano no espaço. Para um ponto \( Q \) com coordenadas cartesianas \( (x, y, z) \), denotamos por \( \rho \) a distância euclidiana à origem:

\[\rho = \sqrt{x^2 + y^2 + z^2} \]

Para descrever a direção de \( Q \), procedemos em duas etapas.

  * Primeiro, consideramos a projeção ortogonal de \( Q \) sobre o plano \( XY \) e denotamos por \( \theta \) o ângulo polar dessa projeção em relação ao semieixo positivo \( x \).
  * Em segundo lugar, introduzimos um ângulo \( \psi \), medido do semieixo positivo \( z \) até o segmento \( OQ \).
  * A tripla \( (\rho, \theta, \psi) \) fornece uma descrição radial–angular do ponto no espaço.


![Coordenadas polares no espaço.](/diagrams/algebrica/polar-coordinates-2-1.png)

Aqui \( \rho \) denota a distância radial, \( \theta \) o ângulo azimutal no plano \( XY \), e \( \psi \) o ângulo zenital medido a partir do semieixo positivo \( z \). A partir das [relações do triângulo retângulo](<../right-triangle-trigonometry/>) na geometria associada, obtém-se:

\[\begin{align} x &= \rho \sin\psi \cos\theta \\\\[6pt] y &= \rho \sin\psi \sin\theta \\\\[6pt] z &= \rho \cos\psi \end{align} \]

Essas fórmulas mostram que as coordenadas cartesianas são recuperadas decompondo o segmento \( OQ \) em uma componente vertical de comprimento \( \rho \cos\psi \) e uma componente horizontal de comprimento \( \rho \sin\psi \), sendo esta última decomposta no plano por meio das usuais relações polares planas. Esse sistema de coordenadas é particularmente adequado a problemas que exibem simetria esférica, nos quais a distância à origem desempenha um papel mais fundamental do que o alinhamento com os eixos coordenados.

## Integração em Coordenadas Polares

Uma das principais razões para introduzir coordenadas polares aparece na [integração](<../indefinite-integrals/>) sobre regiões planas que possuem simetria radial. Quando uma região é descrita mais naturalmente em termos da distância à origem e da abertura angular, as coordenadas cartesianas podem obscurecer a estrutura subjacente. Em coordenadas polares, o elemento de área elementar não é simplesmente o produto de dois diferenciais independentes. Uma pequena região determinada por variações ( d\rho ) e ( d\theta ) tem área:

\[dA = \rho \, d\rho \, d\theta \]

O fator adicional \( \rho \) reflete o fato de que os arcos de circunferência aumentam de comprimento proporcionalmente à distância à origem. Assim, uma integral dupla sobre uma região \( D \) pode ser reescrita como:

\[\iint_D f(x,y)\, dx\,dy = \iint_{D'} f(\rho\cos\theta,\rho\sin\theta)\, \rho \, d\rho\, d\theta \]

onde \( D' \) denota a região correspondente no plano \( (\rho,\theta) \). Essa transformação frequentemente simplifica os cálculos quando a geometria do problema é expressa naturalmente em termos radiais.

## Resumo

Propriedade| Plano| Espaço  
---|---|---  
Coordenadas| \( (\rho,\ \theta) \)| \( (\rho,\ \theta,\ \psi) \)  
Distância radial| \( \rho = \sqrt{x^2 + y^2} \)| \( \rho = \sqrt{x^2 + y^2 + z^2} \)  
De polar para cartesiano| \( x = \rho\cos\theta \) \( y = \rho\sin\theta \)| \( x = \rho\sin\psi\cos\theta \) \( y = \rho\sin\psi\sin\theta \) \( z = \rho\cos\psi \)  
Restrição angular| \( \theta \in [0, 2\pi) \)| \( \theta \in [0, 2\pi),\ \psi \in [0, \pi] \)  
Forma canônica| \( \rho \ge 0,\ \theta \in [0, 2\pi) \)| \( \rho \ge 0,\ \theta \in [0, 2\pi),\ \psi \in [0,\pi] \)  
  
## Referências selecionadas

  * **MIT, S. Widnall, J. Peraire**. [Other Coordinate Systems: Polar, Cylindrical and Spherical](https://ocw.mit.edu/courses/16-07-dynamics-fall-2009/57081b546fff23e6b88dbac0ab859c7d_MIT16_07F09_Lec05.pdf)

  * **University of Maryland**. [Polar Coordinates](https://math.umd.edu/~tjp/141%2010.1%20lecture%20notes.pdf)

  * **University of South Carolina**. [Polar Coordinates](https://people.math.sc.edu/josephcf/Teaching/142/Files/Lecture%20Notes/Chapter11/11.3.pdf)

  * **Purdue University**. [Polar Coordinates and Integration](https://www.math.purdue.edu/~neptamin/324Au17/Notes/15.4/15.4.pdf)
