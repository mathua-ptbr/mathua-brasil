# Polinômios


## Definição

Seja \(\mathbb{R}\) o corpo dos números reais. Um polinômio em uma variável \(x\) com coeficientes em \(\mathbb{R}\) é definido como uma expressão da seguinte forma:

\[a_{n}x^{n}+a_{n-1}x^{n-1}+\dotsb +a_{1}x+a_{0}\]

\(n\) é um número inteiro não negativo e \(a_0, a_1, \ldots, a_n \in \mathbb{R}\) são chamados de coeficientes, com \(a_n \neq 0\). Cada termo \(a_k x^k\) é conhecido como monômio de grau \(k\). Os polinômios são geralmente denotados por \(P(x)\) ou \(p(x)\). O conjunto de todos os polinômios em \(x\) com coeficientes reais é denotado por \(\mathbb{R}[x]\). Esse conjunto forma um anel sob duas operações padrão. Para dois polinômios:

\[P(x) = \sum_{k=0}^{n} a_k x^k\]
\[Q(x) = \sum_{k=0}^{m} b_k x^k\]

a soma é definida somando-se os coeficientes de graus correspondentes:

\[(P + Q)(x) = \sum_{k=0}^{\max(n,m)} (a_k + b_k) \\, x^k\]

O produto de dois polinômios é definido pela convolução de Cauchy de suas sequências de coeficientes:

\[(P \cdot Q)(x) = \sum_{k=0}^{n+m} \left( \sum_{j=0}^{k} a_j b_{k-j} \right) x^k\]

Coeficientes com índices que excedem o grau do respectivo polinômio são definidos como zero. Sob essas duas operações, \(\mathbb{R}[x]\) forma um anel comutativo com identidade e é um domínio de integridade, pois o produto de dois polinômios não nulos nunca é o polinômio nulo.

> O conjunto \(\mathbb{R}[x]\) constitui um anel sob as operações usuais de adição e multiplicação, pois a soma, a diferença ou o produto de quaisquer dois polinômios em \(\mathbb{R}[x]\) resulta em outro polinômio dentro do mesmo conjunto.

## Grau de um polinômio

O grau de um polinômio \(P(x)\) é definido como o maior inteiro \(k\) tal que o coeficiente \(a_k\) é não nulo. Esse grau é denotado por \(\deg P\) ou \(\deg P(x)\). Por exemplo, considere o polinômio:

\[P(x) = 2x^3 - 5x^2 + 3x - 7\]

\(P(x)\) tem grau 3, pois o maior expoente que aparece com coeficiente não nulo é 3. Um polinômio ainda pode ser de grau 3 mesmo que alguns termos intermediários estejam ausentes: o polinômio \(P(x) = 4x^3 + x - 2\) também é de grau 3, apesar da ausência do termo quadrático.

O grau está bem definido devido à exigência de que \(a_n \neq 0\) na definição. O coeficiente líder determina de forma única o termo de maior grau, conhecido como termo líder.

O polinômio nulo, em que todos os coeficientes são zero, é o único polinômio ao qual não se atribui grau no sentido usual. Por convenção, \(\deg 0 = -\infty\), uma escolha motivada pela exigência de que a identidade a seguir permaneça válida mesmo quando um dos dois fatores é o polinômio nulo:

\[\deg(P \cdot Q) = \deg P + \deg Q\]

## Interpolação e grau de um polinômio

Uma implicação importante do conceito de grau de um polinômio é seu papel na interpolação. Dados \(n+1\) pontos distintos \(\alpha_0, \alpha_1, \dots, \alpha_n \in \mathbb{R}\) e valores correspondentes \(\beta_0, \beta_1, \dots, \beta_n \in \mathbb{R}\), existe um único polinômio \(p(x) \in \mathbb{R}[x]\) de grau no máximo \(n\) que satisfaz as seguintes condições:

\[p(\alpha_i) = \beta_i \quad \forall \, i = 0, 1, \dots, n\]

Esse resultado demonstra uma relação direta entre o grau de um polinômio e o número de pontos necessários para determiná-lo de forma única. Especificamente, um polinômio de grau no máximo \(n\) é determinado de forma única por \(n+1\) nós de interpolação distintos. O processo de construir tal polinômio é conhecido como interpolação polinomial. Vários métodos explícitos estão disponíveis para esse propósito, sendo a fórmula de interpolação de Lagrange a abordagem mais clássica.

## Grau de um polinômio e sua interpretação geométrica

O grau de um polinômio influencia diretamente a forma de seu gráfico no plano cartesiano, determinando o comportamento geral e a geometria da curva. Um polinômio de primeiro grau, também chamado de polinômio linear, produz um gráfico que é uma reta da forma:

\[y = mx + q\]

Nessa equação, \(m\) representa o coeficiente angular (também conhecido como inclinação), e \(q\) denota a interseção com o eixo y. Por exemplo, a equação \(y = 2x + 1\) define uma reta específica. O gráfico mostra a equação da reta \( y = 2x + 1 \).

> Na equação de uma reta, o coeficiente angular \( m \) corresponde à derivada quando a reta é tangente ao gráfico de uma função em um dado ponto. Em geral, a derivada de uma função em um ponto fornece o coeficiente angular da reta tangente nesse ponto.


Polinômios de segundo grau, também conhecidos como polinômios quadráticos, têm um gráfico que corresponde a uma parábola da forma:

\[y = ax^2 + bx + c \]

\(a\) determina a concavidade da parábola, \(b\) e \(c\) determinam conjuntamente
a posição do vértice, e \(c\) representa a interseção com o eixo y. O gráfico mostra a equação da parábola \( y = x^2 + 4x - 4.\) Nesse caso, a parábola abre para cima, pois o coeficiente de \( x^2 \) é positivo.


Polinômios de terceiro grau, também conhecidos como polinômios cúbicos, têm um gráfico que corresponde a uma curva cúbica da forma:  
\[y = ax^3 + bx^2 + cx + d \]
em que \( a \) determina a forma geral e a orientação da curva, \( b \) e \( c \) influenciam a curvatura e os pontos de inflexão, e \( d \) representa a interseção com o eixo y.

![Um polinômio de primeiro grau representa uma reta com equação y = mx + q](/diagrams/algebrica/polynomials-1.svg)


## Comportamento no infinito de um polinômio

O comportamento no infinito de um polinômio é determinado exclusivamente por seu termo líder, isto é, o termo de maior grau \(a_n x^n\). À medida que \(|x|\) tende ao infinito, todos os termos de grau inferior tornam-se assintoticamente desprezíveis em comparação com o crescimento imposto pela potência \(x^n\).

Consequentemente, a descrição do comportamento do polinômio para \(x \to -\infty\) e \(x \to +\infty\) reduz-se a analisar a interação entre a paridade do grau \(n\) e o sinal do coeficiente líder \(a_n\).

+ Quando o grau é par, a função \(x^n\) é não negativa para todos os valores reais de \(x\), e o comportamento no infinito é, portanto, simétrico: o polinômio diverge para \(+\infty\) se \(a_n > 0\) e para \(-\infty\) se \(a_n < 0\).

+ Quando o grau é ímpar, a potência \(x^n\) muda de sinal com \(x\), produzindo uma configuração não simétrica em que as duas extremidades do gráfico apontam em direções opostas.

| Grau \(n\) | \(a_n\) | \(x \to -\infty\) | \(x \to +\infty\) | Direção              | Orientação das extremidades    |
|----------------|-----------|----------------------|----------------------|------------------------|---------------|
| par           | \(>0\)  | \(+\infty\)        | \(+\infty\)        | mesma         | \( \nwarrow \) \( \nearrow \)       |
| par           | \(<0\)  | \(-\infty\)        | \(-\infty\)        | mesma         | \( \swarrow \) \( \searrow \)   |
| ímpar            | \(>0\)  | \(-\infty\)        | \(+\infty\)        | oposta    | \( \swarrow \) \( \nearrow \)     |
| ímpar            | \(<0\)  | \(+\infty\)        | \(-\infty\)        | oposta    | \( \nwarrow \)  \( \searrow \)  |

> Em todos os casos, o termo líder determina completamente o comportamento assintótico do polinômio, enquanto a contribuição dos demais termos diminui progressivamente à medida que \(|x|\) aumenta.


Para esclarecer melhor o conceito, consideremos o caso da terceira linha com o seguinte polinômio:
\[ x^3 + 5x^2 + 5x + 1 \]

Nesse caso, o polinômio exibe o comportamento no infinito característico de uma função cúbica com coeficiente líder positivo. À medida que \(x\) tende a \(-\infty\), o termo de maior grau domina e força o gráfico a decrescer sem limite, fazendo a curva descer no lado esquerdo. Por outro lado, à medida que \(x\) tende a \(+\infty\), o termo líder torna-se cada vez mais positivo e impulsiona toda a expressão para cima, fazendo o gráfico subir indefinidamente no lado direito.

| Grau \(n\) | \(a_n\) | \(x \to -\infty\) | \(x \to +\infty\) | Direção              | Orientação das extremidades    |
|----------------|-----------|----------------------|----------------------|------------------------|---------------|
| ímpar            | \(>0\)  | \(-\infty\)        | \(+\infty\)        | oposta    | \( \swarrow \) \( \nearrow \)     |


Esse comportamento produz a conhecida orientação de baixo para cima característica de todos os polinômios de grau ímpar com coeficiente líder positivo. Compreender o comportamento no infinito de um polinômio diretamente a partir de sua estrutura algébrica é especialmente valioso ao estudar o comportamento geral de funções. Ao focar no termo líder \(a_n x^n\), pode-se prever como o gráfico evolui quando \(x \to +\infty\) ou \(x \to -\infty\), pois o rápido crescimento de \(x^n\) domina e torna todas as contribuições de grau inferior desprezíveis. Em muitos casos, identificar o grau do polinômio e o sinal de seu coeficiente líder já fornece uma indicação clara e imediata da forma global da função.


![O gráfico ilustra o comportamento no infinito típico de um polinômio de grau ímpar com coeficiente líder positivo: a curva tende a −∞ quando x→−∞ e sobe em direção a +∞ quando x→+∞.](/diagrams/algebrica/polynomials-3.svg)

## Monômios, binômios, trinômios

Um monômio é uma expressão polinomial composta por apenas um termo, uma constante, uma única variável ou uma combinação de constantes e variáveis elevadas a potências inteiras não negativas. Por exemplo, \(3x^2\) e \(-5y\) são ambos monômios.

Um binômio é uma expressão polinomial composta por dois termos: constantes, variáveis ou o produto de constantes e variáveis elevadas a potências inteiras não negativas. Por exemplo, \(3x + 7\) e \(-2y^2 + 5y\) são ambos binômios.

Um trinômio é uma expressão polinomial composta por três termos, que também podem ser constantes, variáveis ou o produto de constantes e variáveis elevadas a potências inteiras não negativas. Por exemplo, \(x^2-2x + 4\) e \(3y^3 + 2y^2- y\) são ambos trinômios.

## Soma ou diferença de dois polinômios

A soma ou diferença de dois polinômios de mesmo grau resulta em um polinômio de mesmo grau, ou de grau inferior se os termos de maior grau se cancelarem. Por exemplo, se tivermos dois polinômios de grau \(n\), digamos \(P(x)\) e \(Q(x)\), então sua soma ou diferença, denotada por \(P(x) ± Q(x)\), também é um polinômio de grau \(\leq n\).

A soma ou diferença dos dois polinômios é obtida somando ou subtraindo os coeficientes correspondentes dos termos semelhantes.

\[
\begin{align*}
P(x) + Q(x) &= (ax^n + bx^{n-1} + \ldots + z) + (px^n + qx^{n-1} + \ldots + w) \\\\[0.6em]
&= (a+p)x^n + (b+q)x^{n-1} + \ldots + (z+w) \\\\[0.6em]
P(x)-Q(x) &= (ax^n + bx^{n-1} + \ldots + z) - (px^n + qx^{n-1} + \ldots + w) \\\\[0.6em]
&= (a-p)x^n + (b-q)x^{n-1} + \ldots + (z-w)
\end{align*}
\]

## Exemplo 1

Dados dois polinômios \(P(x)\) e \(Q(x)\), calcule a soma \(P(x)\) + \(Q(x)\):

\[ P(x) = x^2 + 3x-1  \]
\[ Q(x) = 2x^2-x + 5 \]

A soma é dada por:

\[ P(x) + Q(x) = \left( x^2 + 3x-1 \right) + (2x^2-x + 5) \]


Removendo os parênteses e agrupando os termos de mesmo grau, obtemos:

\[
\\begin{align}
P(x) + Q(x) &= x^2 + 3x - 1 + 2x^2 - x + 5 \\\\[0.5em]
&= (x^2 + 2x^2) + (3x - x) + (-1 + 5) \\\\[0.5em]
&= 3x^2 + 2x + 4
\\end{align}
\]

O resultado dos dois polinômios \(P(x) + Q(x)\) é expresso como:

\[3x^2 + 2x + 4 \]

## Exemplo 2

Considere dois polinômios \(P(x)\) e \(Q(x)\) de grau \(n\). Como estabelecido acima, sua soma ou diferença é um polinômio de grau no máximo \(n\). O exemplo a seguir ilustra o caso em que o grau diminui estritamente.

\[ P(x) = 2x^2+3x-1 \]
\[ Q(x) = 2x^2-x+5 \]

A diferença \(P(x)-Q(x)\) é:

\[ P(x)-Q(x) = \left( 2x^2+3x-1 \right)-\left( 2x^2-x+5 \right) \]

Expandindo e agrupando os termos de mesmo grau:

\[
\begin{align*}
P(x)-Q(x) &= 2x^2+3x-1-2x^2+x-5 \\\\[0.5em]
&= (2x^2-2x^2)+(3x+x)+(-1-5) \\\\[0.5em]
&= 4x-6
\end{align*}
\]

> Os termos líderes de grau \(n=2\) se cancelam exatamente, reduzindo o resultado a um polinômio de grau \(n-1=1\). Isso confirma que o grau de uma soma ou diferença pode ser estritamente menor que o grau das parcelas.

## Como dividir dois polinômios

Dividir dois polinômios é um processo mais complexo em comparação com sua adição ou subtração. Dados dois polinômios \( P(x) \) e \( D(x) \), é sempre possível determinar dois polinômios \( Q(x) \) e \( R(x) \) tais que:

\[P(x) = Q(x) D(x) + R(x) \]

- \( Q(x) \) é o quociente da divisão.  
- \( R(x) \) é o resto.  
- O grau de \( R(x) \) é estritamente menor que o grau de \( D(x) \)

> Esse resultado é conhecido como algoritmo da divisão de polinômios, ou divisão longa de polinômios. Ele fornece um procedimento sistemático para dividir qualquer polinômio por um polinômio não nulo de grau menor ou igual, garantindo que o resto seja zero ou de grau estritamente menor que o do divisor.


Quando a divisão entre dois polinômios é expressa como um quociente reduzido (sem mostrar explicitamente o resto), obtemos uma função racional definida como:

\[
R(x) = \frac{P(x)}{Q(x)}
\]

em que \( P(x) \) e \( Q(x) \) são polinômios e \( Q(x) \ne 0 \).

> Nesse contexto, vale a pena explorar equações racionais e inequações racionais, que envolvem expressões em que tanto o numerador quanto o denominador são polinômios.

## Fatoração de polinômios

Um número \( \alpha \) é dito raiz do polinômio \( P(x) \) se \( P(\alpha) = 0 \). A raiz \( \alpha \) é chamada de inteira, racional, real ou complexa dependendo de \( \alpha \) ser um número inteiro, um número racional, um número real ou um número complexo.


A existência de raízes em \( \mathbb{C} \) é garantida pelo Teorema Fundamental da Álgebra, que afirma que todo polinômio não constante com coeficientes complexos tem pelo menos uma raiz complexa. Como consequência, qualquer polinômio de grau \( n \) sobre \( \mathbb{C} \) se fatora em exatamente \( n \) fatores lineares, contados com multiplicidade. Sobre \( \mathbb{R} \), a situação é mais sutil: raízes reais podem não existir sempre, e fatores quadráticos irredutíveis sem raízes reais podem aparecer na fatoração.

Sob a hipótese de que todas as raízes são conhecidas, qualquer polinômio \( P(x) \) com \( P(0) \ne 0 \) admite uma representação fatorada em termos de suas raízes:

\[
P(x) = P(0) \prod_{\rho} \left(1 - \frac{x}{\rho} \right)
\]

em que o produto percorre todas as raízes \( \rho \) do polinômio, reais ou complexas, contadas com multiplicidade. Essa representação expressa o polinômio inteiramente em termos dos valores em que ele se anula e torna explícito o papel de cada raiz na estrutura da expressão.


A manipulação de polinômios, juntamente com uma compreensão aprofundada de suas propriedades estruturais, fundamenta uma ampla gama de técnicas em álgebra e análise. Os tópicos a seguir ampliam o material abordado nesta página e são recomendados como continuações naturais.

+ Produtos notáveis
+ Método AC
+ Completar o quadrado
+ O método de Briot-Ruffini

## Equações polinomiais

Uma equação polinomial é uma equação da forma:

\[a_{n}x^{n}+a_{n-1}x^{n-1}+\dotsb +a_{2}x^{2}+a_{1}x+a_{0} = 0\]

As equações polinomiais são classificadas de acordo com o grau do termo líder. Dependendo de seu grau, são chamadas de lineares (grau 1), quadráticas (grau 2), cúbicas (grau 3) ou de grau superior quando \(n > 3\).


![A parábola intersecta o eixo x em dois pontos correspondentes às duas soluções reais da equação. Nesse caso, temos Δ > 0.](/diagrams/algebrica/polynomials-2.svg)

## Funções polinomiais

Uma função polinomial é uma função da forma:

\[y = a_{n}x^{n}+a_{n-1}x^{n-1}+\dotsb +a_{2}x^{2}+a_{1}x+a_{0} \]


Sejam \( p(x) \) e \( q(x) \) dois polinômios. Se as duas funções polinomiais são iguais para todo valor de \( x \), isto é:

\[ p(x) = q(x) \quad \text{para todo } x \]

então os dois polinômios são exatamente os mesmos, ou seja, têm os mesmos coeficientes. Isso é conhecido como princípio de identidade dos polinômios.


As funções polinomiais possuem várias propriedades analíticas notáveis.

+ Seu domínio é toda a reta real \(\mathbb{R}\), e elas são contínuas e suaves em todos os pontos, sem descontinuidades, singularidades, cúspides ou cantos.
+ Como consequência de sua regularidade global, as funções polinomiais não admitem assíntotas de nenhum tipo.
+ Quanto à simetria, uma função polinomial ímpar tem um ponto de inflexão na origem \((0,0)\), enquanto uma função polinomial par atinge um máximo ou mínimo local em \(x = 0\).
