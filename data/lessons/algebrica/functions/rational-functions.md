> Conteúdo adaptado de [Algebrica](https://algebrica.org/rational-functions/), CC BY-NC 4.0

## O que são funções racionais

Funções racionais são [funções](<../functions>) em que tanto o numerador quanto o denominador são [polinômios](<../polynomials>), tipicamente de graus \(n\) e \(m\). Costumam ser escritas na forma

\[y = \frac{P(x)}{Q(x)} \]

em que \(P(x)\) e \(Q(x)\) são polinômios e \(Q(x) \neq 0\). Em sua forma mais explícita, uma função racional pode ser expressa como

\[y = \frac{a_n x^n + a_{n-1} x^{n-1} + \dots + a_1 x + a_0}{b_m x^m + b_{m-1} x^{m-1} + \dots + b_1 x + b_0} \]

Para tornar essa estrutura mais concreta, considere a função simples:

\[R(x) = \frac{2x + 3}{x - 1} \]

Nesse exemplo, tanto o numerador quanto o denominador são polinômios do primeiro grau. A expressão está bem definida para todo número real, exceto o valor que anula o denominador. Aqui isso ocorre em \(x = 1\), que, portanto, deve ser excluído. O [domínio](<../determining-the-domain-of-a-function/>) da função é:

\[{\, x \in \mathbb{R} : x \neq 1 \,} \]

Mesmo em um caso tão elementar, vemos as características típicas de uma função racional: uma forma algébrica claramente reconhecível, um domínio determinado pelos pontos em que o denominador se anula e um comportamento que pode ser explorado mais a fundo por meio de limites, assíntotas e simplificação algébrica.

## Propriedades

  * [Domínio](<../determining-the-domain-of-a-function/>): é formado por todos os números reais, exceto aqueles que anulam o denominador \( Q(x) \). \(D = \mathbb{R} \setminus { x \in \mathbb{R} \mid Q(x) = 0 .}\)
  * Imagem: representa o conjunto de todos os [valores reais](<types-of-numbers>) que a função é capaz de assumir, exceto aqueles que são inerentemente inalcançáveis com base na estrutura algébrica da função. Em essência, depende da forma específica e do comportamento da função.


##### Quanto à [paridade ou imparidade](<../even-and-odd-functions/>) da função, bem como à sua limitação, [monotonicidade](<../increasing-and-decreasing-functions/>), concavidade e convexidade, essas propriedades não podem ser determinadas de antemão. Dependem inteiramente da forma específica da função racional em questão.

## Continuidade das funções racionais

As funções racionais estão entre os objetos mais bem comportados da análise real no que diz respeito à continuidade. Como são definidas como razões de polinômios e os polinômios são contínuos para todos os números reais, uma função racional é automaticamente contínua em qualquer ponto \(x_0\) em que \(Q(x_0) \neq 0\). Possíveis descontinuidades ocorrem apenas nas soluções de:

\[Q(x) = 0 \]

em que a expressão não está definida. Mesmo nesses casos, o tipo de descontinuidade é altamente estruturado. Se o numerador e o denominador se anulam simultaneamente:

\[P(x_0) = 0 \quad Q(x_0) = 0 \]

a descontinuidade pode ser removível, pois muitas vezes é possível cancelar um fator comum. Se, em vez disso,

\[P(x_0) \neq 0 \quad Q(x_0) = 0 \]

a função diverge e surge uma assíntota vertical.

###### Como seu comportamento é ditado por propriedades algébricas, as funções racionais são contínuas em todo o seu domínio e exibem apenas um conjunto pequeno e previsível de descontinuidades.

## Limites no infinito para funções racionais

Para entender como uma função racional se comporta para valores muito grandes de \(x\), basta examinar a rapidez com que o numerador e o denominador crescem. Longe da origem, os termos de menor grau tornam-se desprezíveis, e a função é essencialmente governada pelos graus e pelos coeficientes principais dos dois polinômios. Considere: \[R(x) = \frac{P(x)}{Q(x)} \] em que \(P(x)\) e \(Q(x)\) têm graus \(n\) e \(m\). A comparação entre \(n\) e \(m\) determina o comportamento da função quando \(x \to \pm\infty\):

Se \(n < m\), o denominador domina e o limite é: \[\lim_{x \to \pm\infty} R(x) = 0 \]

Se \(n = m\), os termos de maior grau se equilibram. O limite passa a ser a razão dos coeficientes principais:  
\[\lim_{x \to \pm\infty} R(x) = \frac{a_n}{b_m} \]

Se \(n = m + 1\), a função se comporta como uma reta para \(|x|\) grande, dando origem a uma assíntota oblíqua. Embora o limite não exista como número finito, a diferença: \[R(x) - (ax + b) \] tende a zero para uma reta adequada \(ax + b\).

Se \(n > m + 1\), o numerador cresce rápido demais, e a função diverge, dependendo dos sinais dos termos principais:  
\[\lim_{x \to \pm\infty} R(x) = \pm\infty \]

##### Esses casos oferecem uma maneira estruturada de prever o comportamento de longo alcance de qualquer função racional simplesmente observando os graus dos polinômios envolvidos, sem a necessidade de manipulação algébrica detalhada.

## Limites em pontos em que o denominador se anula

Ao analisar uma função racional, as situações mais delicadas surgem nos valores de \(x\) para os quais o denominador se anula. Em torno desses pontos, o comportamento da função pode mudar drasticamente, e entender o que acontece exige distinguir dois casos fundamentalmente diferentes. No primeiro caso, o denominador se anula em um ponto \(x_0\) enquanto o numerador permanece não nulo. Isso corresponde à situação: \[Q(x_0) = 0 \qquad P(x_0) \neq 0 \] Perto de \(x_0\), a expressão se parece com: \[\frac{P(x_0)}{0} \] o que indica que a função cresce sem limite à medida que \(x\) se aproxima desse valor. O que surge é uma verdadeira assíntota vertical, e o limite assume a forma: \[\lim_{x \to x_0^\pm} R(x) = \pm\infty \] com o sinal determinado por como o denominador varia em cada lado de \(x_0\).


Uma situação diferente ocorre quando tanto o numerador quanto o denominador se anulam no mesmo ponto, o que produz a forma indeterminada  
\[\frac{0}{0} \] Nesse cenário, o valor do limite não pode ser inferido diretamente dos polinômios calculados em \(x_0\). A função pode se simplificar para algo bem comportado, pode divergir ou pode levar a um limite finito após uma manipulação adequada. Para descobrir o que realmente acontece, costuma-se fatorar tanto o numerador quanto o denominador para cancelar eventuais fatores comuns, ou aplicar a [regra de L’Hôpital](<../hopital-rule/>) quando suas condições são satisfeitas.

## Assíntotas

As funções racionais sempre exibem pelo menos um tipo de [assíntota](<../asymptotes/>), cuja natureza depende da estrutura específica da função. Em geral, podem ser identificados os seguintes casos:

  * Se \( Q(x_0) = 0 \) e \( P(x_0) \neq 0 \), então \( x = x_0 \), isto é, o ponto em que o denominador se anula, é uma assíntota vertical.
  * Se o grau de \( P(x) \) é igual ao grau de \( Q(x) \), ou seja, \( n = m \), a função tem uma assíntota horizontal na razão dos coeficientes principais \(a_n/b_m\). Se \( n < m \), a assíntota horizontal é o eixo x, representado pela reta \( y = 0 \).
  * Por fim, uma assíntota oblíqua pode ocorrer quando o grau do polinômio \( P(x) \) é maior que o grau de \( Q(x) \), especificamente quando \( n = m + 1 \).


## Derivadas e integrais

As funções racionais são [contínuas](<../continuous-functions/>) e diferenciáveis em todo o seu domínio. Não é possível fornecer uma única forma geral para a [derivada](<../derivatives>), mas a expressão usada para calculá-la é dada pela seguinte fórmula:

\[\frac{d}{dx} \left[ \frac{N(x)}{D(x)} \right] = \frac{N'(x)D(x) - N(x)D'(x)}{[D(x)]^2} \]


Da mesma forma, não existe um único método padrão para integrar funções racionais; o processo de integração depende inteiramente da forma específica da função. No entanto, em geral, a [integral de uma função racional](<../integral-of-rational-functions/>) pode ser calculada aplicando a seguinte fórmula:

\[\int \frac{N(x)}{D(x)} \, dx = \int Q(x) \, dx + \int \frac{R(x)}{D(x)} \, dx \]

  * \( Q(x) \) é o quociente obtido da divisão de \( N(x) \) por \( D(x) \).
  * \( R(x) \) é o resto da divisão.
