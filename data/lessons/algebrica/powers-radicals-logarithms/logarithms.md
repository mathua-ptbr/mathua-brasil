# Logaritmos


## Definição

Se \(a\) e \(b\) são números reais positivos, com \(a \neq 1\), o logaritmo de \(b\) na base \(a\), denotado por \(\log_a(b)\), é definido como o número real \(c\) tal que \(a^c = b\).

\[\log_a{b} = c \iff a^c = b \]

As seguintes condições devem ser satisfeitas:

\[a>0 \quad a \neq 1 \quad b > 0 \]

Em termos mais simples, o logaritmo de um número refere-se ao expoente ao qual uma base especificada deve ser elevada para se obter esse número. Portanto, o logaritmo é a operação inversa da exponenciação.

+ \(a\) é a base do logaritmo.
+ \(b\) é o logaritmando.

> Para esclarecer o conceito, consideremos um exemplo simples: \(\log{_2}8 = 3 \to 2^3 =8\).


A condição \( a \neq 1 \) é essencial. De fato, quando \( a = 1 \), a expressão exponencial \( a^x \) torna-se \( 1^x = 1 \quad \forall \\, x \in \mathbb{R} \) Nesse caso, a função exponencial é constante e, portanto, não é invertível. Como o logaritmo é definido como a operação inversa da exponenciação, ele não pode ser definido quando a base é igual a 1. Por esse motivo, a base de um logaritmo deve satisfazer \( a > 0 \) e \( a \neq 1 \).

## Identidades básicas

Compreender logaritmos exige uma revisão do conceito de potências, pois essas duas ideias matemáticas estão intimamente relacionadas. As identidades a seguir decorrem diretamente do princípio de que os logaritmos são a operação inversa da exponenciação:

\[a^0 = 1 \to \log{_a}1 = 0 \]
\[a^1 = a \to \log{_a}a = 1 \]

Como a exponencial é sempre positiva, não é possível determinar o logaritmo de um número negativo. Em termos formais, \(\nexists\) um número \(c \in \mathbb{R}\) tal que \(a^c < 0\).

+ Logaritmos de base \(e\), conhecidos como logaritmos naturais ou neperianos, são geralmente denotados como \( \ln a \) sem especificar a base, em que \(e \approx 2{,}71828\) é o número de Euler, a base da função exponencial natural \(e^x\).

+ Logaritmos de base 10, conhecidos como logaritmos decimais, são geralmente denotados como \( \text{Log} a \) sem especificar a base.

> O logaritmo de base 10 é especialmente útil ao lidar com números muito grandes ou muito pequenos. Ele ajuda a reduzir a escala, tornando os valores mais fáceis de interpretar e comparar. Por isso, é comumente usado em áreas científicas e técnicas, frequentemente representado em escalas logarítmicas.

## Função logarítmica

Como apresentado anteriormente, a função logarítmica é a inversa da função exponencial. Consequentemente, seu domínio e sua imagem são invertidos em relação à função exponencial. Uma função logarítmica é geralmente expressa na seguinte forma:

\[
\log_a : (0,+\infty) \to \mathbb{R}, \quad a > 0,\\; a \neq 1
\]

O domínio é \(x \in \mathbb{R}^+ \) e a imagem é \(\mathbb{R}\). A função é contínua e diferenciável em \( (0,+\infty) \).


![Representação gráfica da função logₐ x com a > 1.](/diagrams/algebrica/logarithms-1.svg)

![Representação gráfica da função logₐ x com 0 < a < 1.](/diagrams/algebrica/logarithms-2.svg)

O gráfico acima ilustra o comportamento monótono e as propriedades assintóticas da função logarítmica. Para valores de \( a > 1 \), a função \(f(x) = \log_a x\) é estritamente crescente em \( (0,+\infty) \). Ela tem uma assíntota vertical em \( x = 0 \), e seus limites são:

\[
\begin{aligned}
\lim_{x \to 0^+} \log_a x &= -\infty \\\\[8pt]
\lim_{x \to +\infty} \log_a x &= +\infty
\end{aligned}
\]


Para \( 0 < a < 1 \), a função é estritamente decrescente em \( (0,+\infty) \). A reta \( x = 0 \) é novamente uma assíntota vertical, mas o comportamento no limite é invertido:

\[
\begin{aligned}
\lim_{x \to 0^+} \log_a x &= +\infty \\\\[8pt]
\lim_{x \to +\infty} \log_a x &= -\infty
\end{aligned}
\]

> A função logarítmica é utilizada em diversas áreas do conhecimento, por exemplo na ciência da computação, em que é fundamental para a análise da complexidade de algoritmos. Por exemplo, algoritmos como a busca binária apresentam complexidade de tempo logarítmica, indicando que seu desempenho permanece eficiente à medida que o tamanho da entrada aumenta. Essa característica demonstra como o crescimento logarítmico possibilita representações concisas e eficazes de processos exponenciais.

## Propriedades dos logaritmos

Os logaritmos têm propriedades que facilitam a manipulação de expressões e equações matemáticas. Essas propriedades estão fundamentalmente ligadas às das funções exponenciais, pois cada identidade logarítmica decorre diretamente de uma lei correspondente dos expoentes.

Como o logaritmo é definido como a inversa da função exponencial, as seguintes identidades são válidas:

\[
a^{\log_a x} = x \qquad \forall x \in (0,+\infty)
\]

\[
\log_a(a^x) = x \qquad \forall x \in \mathbb{R}
\]


A regra do produto afirma que o logaritmo de um produto de dois números é igual à soma de seus logaritmos na mesma base: \[\log_a(xy) = \log_ax + \log_ay \]


A regra do quociente afirma que o logaritmo de um quociente de dois números é igual à diferença entre o logaritmo do numerador e o do denominador: \[ \log_a{\frac{x}{y}} = \log_ax-\log_ay  \] A partir da expressão anterior, se o numerador \(x\) for igual a 1, obtemos: \[ \log_a{\frac{1}{y}} = -\log_ay \] Isso significa que o logaritmo do inverso de um número \(\frac{1}{y}\) é o oposto de seu logaritmo, e isso é chamado de cologaritmo, indicado como: \[\text{colog}_a{y} = -log_a{y} = \log_a{\frac{1}{y}}\]


A propriedade do logaritmo de uma potência afirma que o logaritmo de uma potência de um número é igual ao produto do expoente pelo logaritmo do número da base: \[ \log{_a}x^n = n \cdot \log{_a}x \] Essa propriedade decorre diretamente das propriedades das exponenciais, pois uma expressão como \( x^n \) pode ser entendida como o resultado da multiplicação de \( x \) por si mesmo \( n \) vezes.


Da propriedade anterior e da propriedade dos radicais, segue que o logaritmo de um radical é igual ao quociente entre o logaritmo do radicando e o índice da raiz: \[\log_a\sqrt[n]{b} = \frac{1}{n}\log_ab \]

## Desigualdade fundamental para o logaritmo natural

Uma desigualdade fundamental envolvendo o logaritmo natural \(\ln\) é dada por:

\[
\ln x \le x - 1 \qquad \forall x > 0
\]

Essa igualdade vale se e somente se \( x = 1 \). Esse resultado decorre diretamente da concavidade da função \( \ln x \) no intervalo \( (0,+\infty) \). Como a segunda derivada satisfaz:

\[
(\ln x)^{\prime\prime} = -\frac{1}{x^2} < 0 \qquad \forall x > 0
\]

O gráfico do logaritmo sempre fica abaixo de cada uma de suas retas tangentes. Em particular, considere a tangente em \( x = 1 \), em que:

\[
\ln 1 = 0 \quad \text{e} \quad (\ln x)' \big|_{x=1} = 1
\]

A equação da reta tangente é:

\[
y = x - 1
\]

Portanto, a desigualdade expressa o fato geométrico de que a curva \( y = \ln x \) não se eleva acima de sua tangente em \( x = 1 \).


![lnx é uma função côncava e permanece sempre abaixo de sua reta tangente em x = 1.](/diagrams/algebrica/logarithms-3.svg)

## O papel dos logaritmos na estrutura algébrica

O logaritmo atua como uma ponte estrutural entre dois sistemas algébricos distintos. No conjunto dos números reais positivos \((0,+\infty)\), a multiplicação é a operação principal, enquanto a adição desempenha esse papel em \(\mathbb{R}\). O logaritmo conecta esses sistemas transformando relações multiplicativas em relações aditivas. Por exemplo, considere o seguinte produto:

\[
x^3 y^2
\]

Aplicando logaritmos, obtemos:

\[
\log_a(x^3 y^2) = 3\log_a x + 2\log_a y
\]

Esse processo converte a estrutura multiplicativa, caracterizada por produtos e potências, em uma estrutura aditiva, caracterizada por somas e múltiplos escalares. Nesse contexto, o logaritmo funciona como um homomorfismo do grupo multiplicativo \((0,+\infty)\) para o grupo aditivo \(\mathbb{R}\), preservando a estrutura subjacente enquanto altera a operação. As regras logarítmicas usuais fornecem formulações algébricas exatas dessa transformação.

> Um homomorfismo é uma função entre duas estruturas algébricas que preserva a operação, ou seja, \(\varphi(x \star y) = \varphi(x) \circ \varphi(y)\). Aqui \( \star \) e \( \circ \) denotam as operações das duas estruturas algébricas, como adição ou multiplicação.

## Exemplo 1

Vamos simplificar a seguinte expressão logarítmica usando as propriedades dos logaritmos:

\[
\log_a \left( \frac{x^3 \cdot y}{z^2} \right)
\]

Primeiro, aplicamos a regra do quociente, que afirma que o logaritmo de um quociente é a diferença entre os logaritmos do numerador e do denominador:

\[
\log_a \left( \frac{x^3 \cdot y}{z^2} \right) = \log_a(x^3 \cdot y) - \log_a(z^2)
\]

Em seguida, aplicamos a regra do produto, que nos diz que o logaritmo de um produto é a soma dos logaritmos dos fatores:

\[
\log_a(x^3 \cdot y) = \log_a(x^3) + \log_a(y)
\]

Assim, a expressão torna-se:

\[
\log_a \left( \frac{x^3 \cdot y}{z^2} \right) = \log_a(x^3) + \log_a(y) - \log_a(z^2)
\]

Agora, aplicamos a regra da potência, que afirma que o logaritmo de uma potência é o expoente vezes o logaritmo da base:

\[
\log_a(x^3) = 3 \log_a(x) \quad \text{e} \quad \log_a(z^2) = 2 \log_a(z)
\]

Por fim, substituímos e simplificamos, obtendo a expressão:

\[
\log_a \left( \frac{x^3 \cdot y}{z^2} \right) = 3 \log_a(x) + \log_a(y) - 2 \log_a(z)
\]

## Mudança de base de um logaritmo

Qualquer logaritmo de base \(a\) pode ser representado como a razão de logaritmos com uma base comum. Especificamente, um logaritmo de base \(a\) e logaritmando \(b\) pode ser escrito como a razão de dois logaritmos de base \(p\), em que o numerador tem logaritmando \(b\) e o denominador tem logaritmando \(a\):

\[\log{_a}b = \frac{\log{_p}b}{\log{_p}a} \]

> Essa propriedade é vantajosa porque simplifica significativamente os cálculos em diversos contextos.

## Exemplo 2

Vamos usar um exemplo simples para demonstrar a fórmula de mudança de base dos logaritmos. De acordo com a definição de logaritmo, o logaritmo de base \(a\) de um número \(x\), denotado por \(\log_a(x)\), representa o expoente ao qual devemos elevar a base \(a\) para obter o número \(x\). Podemos escrever a propriedade de mudança de base como:

\[\log_a(x) = \frac{\log_b(x)}{\log_b(a)}\]

Consideremos a substituição \( y = \log_a(x) \), o que significa, de acordo com a definição de logaritmo, \( a^y = x \). Temos:

\[\log_b(a^y) = \log_b(x)\]


Pela propriedade da potência de um logaritmo, obtemos:

\[y \cdot \log_b(a) = \log_b(x)\]


Agora, dividindo ambos os lados por \(\log_b(a) \), obtemos:

\[y = \frac{\log_b(x)}{\log_b(a)}\]

Como \( y = \log_a(x) \), provamos que:

\[\log_a(x) = \frac{\log_b(x)}{\log_b(a)}\]

## Equações logarítmicas

Equações logarítmicas são expressões matemáticas nas quais a variável aparece dentro de uma função logarítmica. Resolver tais equações exige uma compreensão aprofundada das propriedades dos logaritmos, que são essenciais para isolar e determinar o valor da variável. Uma equação logarítmica típica é estruturada da seguinte forma:

\[ \log_af(x) = g(x) \]

+ \( a \) é a base do logaritmo e deve satisfazer a condição \( a \gt 0, a\\neq 1.\)

+ A função \(f(x)\) é o logaritmando e deve ser maior que zero. Essa exigência surge porque a função logarítmica é definida apenas para números positivos.
## O logaritmo natural

Do ponto de vista analítico, o logaritmo natural é definido independentemente da exponenciação por meio de uma integral definida. Para todo número real \( x > 0 \), o logaritmo natural é dado por:

\[
\ln x = \int_1^x \frac{1}{t} \\, dt
\]

Essa definição garante que \( \ln x \) está bem definido para todos os números reais positivos, pois a função \( \frac{1}{t} \) é contínua em \( (0,+\infty) \). Pelo Teorema Fundamental do Cálculo, o logaritmo natural é diferenciável e satisfaz:

\[
(\ln x)' = \frac{1}{x} \qquad x>0
\]

Além disso, o logaritmo natural é estritamente crescente porque sua derivada é positiva em \( (0,+\infty) \). Ele também é côncavo, pois:

\[
(\ln x)^{\prime\prime}= -\frac{1}{x^2} < 0
\]


A função exponencial \( e^x \) é definida como a inversa de \( \ln x \). Uma vez estabelecido o logaritmo natural, os logaritmos de qualquer base \( a>0 \), \( a\neq 1 \), são definidos por:

\[
\log_a x = \frac{\ln x}{\ln a}
\]

Essa construção oferece uma base analítica rigorosa para os logaritmos e explica sua continuidade, diferenciabilidade e propriedades estruturais.

## A desigualdade MA-MG via logaritmos

A média aritmética e a média geométrica de um conjunto finito de números reais positivos satisfazem uma desigualdade fundamental: a média aritmética é sempre maior ou igual à média geométrica. Para números reais positivos \(x_1, x_2, \ldots, x_n\), isso é enunciado como:

\[
\frac{x_1 + x_2 + \cdots + x_n}{n} \geq \left( x_1 x_2 \cdots x_n \right)^{\frac{1}{n}}
\]

com igualdade se e somente se \(x_1 = x_2 = \cdots = x_n\). O logaritmo fornece uma das provas mais elegantes desse resultado, baseando-se em um único argumento de concavidade.


A observação fundamental é que \(\ln\) é uma função estritamente côncava em \((0,+\infty)\), pois sua segunda derivada satisfaz \((\ln x)'' = -1/x^2 < 0\) para todo \(x > 0\). Como \(\ln\) é côncava, vale o seguinte para quaisquer números reais positivos \(x_1, \ldots, x_n\):

\[
\frac{1}{n} \sum_{i=1}^{n} \ln x_i \leq \ln\\!\left( \frac{1}{n} \sum_{i=1}^{n} x_i \right)
\]

O lado esquerdo é a média aritmética de \(\ln x_1, \ldots, \ln x_n\), que, pela forma logarítmica da média geométrica, é igual a \(\ln M_g\). O lado direito é \(\ln M_a\), em que \(M_a\) denota a média aritmética. A desigualdade, portanto, torna-se:

\[
\ln M_g \leq \ln M_a
\]

Como \(\ln\) é estritamente crescente, isso é equivalente a \(M_g \leq M_a\), que é a desigualdade MA-MG. A igualdade vale se e somente se todos os argumentos forem iguais, ou seja, \(x_1 = x_2 = \cdots = x_n\).

> Essa prova torna explícito o papel estrutural do logaritmo: ao mapear a estrutura multiplicativa de \(M_g\) na estrutura aditiva de \(M_a\), ele reduz a desigualdade entre dois tipos diferentes de média a uma única propriedade analítica de \(\ln\).
