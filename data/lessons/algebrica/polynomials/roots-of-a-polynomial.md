# Raízes de um Polinômio

![Gráfico mostrando raízes de um polinômio no eixo x](svg/polynomial-roots-graph.svg)

## Definição

Seja \(p(x)\) um polinômio com coeficientes em um corpo \(\mathbb{F}\), tipicamente \(\mathbb{R}\) ou \(\mathbb{C}\). Uma raiz, ou zero, de \(p\) é qualquer elemento \(r \in \mathbb{F}\) tal que:

\[
p\(r\) = 0
\]

Dado um polinômio da forma:

\[
p(x) = a_n x^n + a_{n-1} x^{n-1} + \cdots + a_1 x + a_0
\]

com \(a_n \neq 0\), o elemento \(r\) é uma raiz precisamente quando a substituição \(x = r\) produz o valor \(p\(r\) = a_n r^n + a_{n-1} r^{n-1} + \cdots + a_1 r + a_0 = 0\). Os termos raiz e zero são usados de forma intercambiável.

Para um polinômio \(p : \mathbb{R} \to \mathbb{R}\), as raízes reais são as interseções de seu gráfico com o eixo \(x\). A multiplicidade de uma raiz afeta localmente o gráfico. Em uma raiz simples, de multiplicidade um, o gráfico cruza o eixo \(x\) de forma limpa e não é tangente a ele.

Para uma raiz de multiplicidade par, o gráfico toca o eixo \(x\), mas não o cruza. Como \((x - r)^m \geq 0\) para \(m\) par, o polinômio não muda de sinal em \(r\), e o gráfico retorna ao mesmo lado do eixo.

Para raízes de multiplicidade ímpar maior que um, isto é, \(m \geq 3\), o gráfico cruza o eixo, mas parece mais achatado no ponto de interseção. O achatamento torna-se mais pronunciado à medida que a multiplicidade aumenta, dando à curva uma aparência de inflexão.


Essas propriedades decorrem da fatoração local:

\[
p(x) = (x - r)^m q(x)
\]

com \(q\(r\) \neq 0\). Como \(q\) é contínuo e não nulo em \(r\), ele mantém um sinal constante em alguma vizinhança de \(r\), de modo que o sinal de \(p(x)\) próximo de \(r\) é determinado inteiramente pelo fator \((x - r)^m\).

- Quando \(m\) é ímpar, \((x - r)^m\) muda de sinal à medida que \(x\) passa por \(r\), então \(p\) cruza o eixo.
- Quando \(m\) é par, \((x - r)^m \geq 0\) em ambos os lados de \(r\), então \(p\) não muda de sinal e o gráfico retorna ao mesmo lado do eixo.

Um polinômio não nulo de grau \(n\) sobre qualquer corpo tem no máximo \(n\) raízes, contadas com multiplicidade. Essa propriedade decorre do fato de que um polinômio de grau \(n\) não pode ser divisível por mais de \(n\) fatores lineares.

> Dois polinômios distintos de grau no máximo \(n\) não podem coincidir em mais de \(n\) pontos. Se \(p(x) - q(x)\) tem grau no máximo \(n\) e se anula em \(n + 1\) pontos, então \(p \equiv q\).

## Multiplicidade de uma raiz

A noção de multiplicidade refina a definição de raiz ao quantificar quantas vezes um dado valor é raiz. Seja \(p(x)\) um polinômio com coeficientes em um corpo \(\mathbb{F}\), e seja \(r \in \mathbb{F}\) uma raiz de \(p(x)\). A multiplicidade de \(r\) é o maior inteiro positivo \(m\) tal que \((x - r)^m\) divide \(p(x)\) em \(\mathbb{F}[x]\), enquanto \((x - r)^{m+1}\) não divide. Equivalentemente, \(p(x)\) admite a fatoração:

\[
p(x) = (x - r)^m q(x)
\]

com \(q\(r\) \neq 0\). O polinômio \(q(x)\) reúne todos os fatores restantes de \(p(x)\), e a condição \(q\(r\) \neq 0\) garante que o expoente \(m\) não pode ser aumentado.

Uma raiz de multiplicidade um é chamada de raiz simples. Uma raiz de multiplicidade dois ou mais é chamada de raiz múltipla, com nomes específicos atribuídos aos casos mais baixos: uma raiz de multiplicidade dois é uma raiz dupla, uma raiz de multiplicidade três é uma raiz tripla. A soma das multiplicidades de todas as raízes de um polinômio de grau \(n\) não pode exceder \(n\). Quando a igualdade vale, o polinômio se decompõe completamente em fatores lineares sobre \(\mathbb{F}\):

\[
p(x) = a_n (x - r_1)^{m_1} (x - r_2)^{m_2} \cdots (x - r_k)^{m_k}
\]

com \(m_1 + m_2 + \cdots + m_k = n\). Sobre o corpo dos números complexos, o teorema fundamental da álgebra garante que essa decomposição completa sempre existe.

A multiplicidade admite uma caracterização diferencial em termos das derivadas de \(p(x)\). O elemento \(r\) é uma raiz de multiplicidade \(m\) de \(p(x)\) se e somente se:

\[
p\(r\) = p'\(r\) = p''\(r\) = \cdots = p^{(m-1)}\(r\) = 0
\]

e

\[
p^{(m)}\(r\) \neq 0
\]

Esse critério fornece um método construtivo para determinar a multiplicidade de uma raiz conhecida: as derivadas sucessivas de \(p(x)\) são calculadas em \(r\) até que se obtenha o primeiro valor não nulo, e a ordem dessa derivada coincide com a multiplicidade.

> A caracterização diferencial explica o comportamento gráfico descrito acima. Em uma raiz simples, o polinômio se anula, mas sua derivada não, então o gráfico cruza o eixo \(x\) com coeficiente angular não nulo. Em uma raiz de multiplicidade \(m \geq 2\), as primeiras \(m-1\) derivadas também se anulam em \(r\), e o gráfico torna-se cada vez mais achatado no ponto de interseção à medida que \(m\) cresce.

## Teorema das raízes racionais

Dado um polinômio com coeficientes inteiros:

\[
p(x) = a_n x^n + \cdots + a_0 \in \mathbb{Z}[x]
\]

o teorema das raízes racionais identifica um conjunto finito de candidatos a raízes racionais. Se \(r = s/q\) na forma irredutível, com \(s, q \in \mathbb{Z}\) e \(q > 0\), é uma raiz de \(p(x)\), então necessariamente \(s \mid a_0\) e \(q \mid a_n\).

O teorema reduz a busca por raízes racionais a uma coleção finita de frações, cada uma das quais pode ser verificada por substituição direta ou divisão sintética.

## O teorema fundamental da álgebra

No corpo dos números complexos \(\mathbb{C}\), todo polinômio não constante tem pelo menos uma raiz. Aplicando o teorema do fator repetidamente, qualquer polinômio de grau \(n \geq 1\) se decompõe completamente em fatores lineares sobre \(\mathbb{C}\):

\[
p(x) = a_n (x - r_1)^{m_1}(x - r_2)^{m_2} \cdots (x - r_k)^{m_k}
\]

onde \(m_1 + m_2 + \cdots + m_k = n\). Contando as raízes com suas multiplicidades, um polinômio de grau \(n\) tem exatamente \(n\) raízes em \(\mathbb{C}\). Essa propriedade caracteriza \(\mathbb{C}\) como um corpo algebricamente fechado. Sobre \(\mathbb{R}\), as raízes complexas de um polinômio real ocorrem em pares conjugados. Se \(r = \alpha + \beta i\) com \(\beta \neq 0\) é uma raiz de \(p \in \mathbb{R}[x]\), então \(\bar{r} = \alpha - \beta i\) também é uma raiz, e os dois fatores se combinam em um quadrático irredutível sobre \(\mathbb{R}\):

\[
(x - r)(x - \bar{r}) = x^2 - 2\alpha x + (\alpha^2 + \beta^2)
\]

Todo polinômio real de grau ímpar, portanto, tem pelo menos uma raiz real. A forma fatorada também estabelece uma relação direta entre raízes e coeficientes. Expandindo o produto:

\[
a_n(x - r_1)(x - r_2)\cdots(x - r_n)
\]

e comparando com a forma padrão:

\[
a_n x^n + a_{n-1}x^{n-1} + \cdots + a_0
\]

obtêm-se as relações de Girard, que expressam cada coeficiente como um polinômio simétrico elementar nas raízes. Em particular:

\[
r_1 + r_2 + \cdots + r_n = \frac{-a_{n-1}}{a_n}
\]

\[
r_1 r_2 \cdots r_n = \frac{(-1)^n a_0}{a_n}
\]

O caso quadrático é tratado em detalhes na página sobre trinômios.

## Encontrando raízes: uma visão geral dos métodos

Para polinômios de grau 1 e 2, as fórmulas exatas são elementares. Um polinômio linear \(ax + b\) tem a raiz única \(x = -b/a\). Para um quadrático \(ax^2 + bx + c\), as raízes são dadas pela fórmula de Bhaskara:

\[
x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}
\]

A quantidade \(\Delta = b^2 - 4ac\) é o discriminante.

- Se \(\Delta > 0\), o polinômio tem duas raízes reais distintas.
- Se \(\Delta = 0\), ele tem uma raiz real de multiplicidade 2.
- Se \(\Delta < 0\), ele tem duas raízes complexas conjugadas.

> Também existem soluções em forma fechada para o grau 3 (fórmula de Cardano) e o grau 4 (método de Ferrari), embora sejam consideravelmente mais complicadas. Para graus superiores, o problema exige técnicas mais avançadas.


As raízes de um polinômio são precisamente as soluções da equação polinomial correspondente \(p(x) = 0\), e os métodos descritos acima se aplicam diretamente a ambos os contextos.

Uma aplicação importante das raízes de polinômios ocorre na decomposição em frações parciais, em que uma função racional \(P(x)/Q(x)\) é expressa como uma soma de termos mais simples. A estrutura desses termos é determinada pelas raízes e multiplicidades do denominador \(Q(x)\). Raízes simples de \(Q(x)\) correspondem a fatores lineares distintos, enquanto raízes repetidas resultam em sequências de termos com ordem crescente.
