# Radicais


## Definição de radicais

Os radicais surgem do problema de resolver equações da forma \( x^n = a \), em que \( n \in \mathbb{N} \), \( n \ge 2 \), e \( a \in \mathbb{R} \). Nesse contexto, a raiz \( n \)-ésima de um número é definida como um valor cuja \( n \)-ésima potência resulta no número original.

Quando \( a \ge 0 \), a raiz \( n \)-ésima real principal de \( a \) é o único número real não negativo \( b \) que satisfaz \( b^n = a \). Esse valor é denotado por \( \sqrt[n]{a} \). A propriedade que o define é que \( \sqrt[n]{a} = b \) se, e somente se, \( b^n = a \) e \( b \ge 0 \). A condição \( b \ge 0 \) garante a unicidade no caso real quando \( n \) é par.

O valor \( a \) é chamado de radicando, e o inteiro \( n \) é conhecido como índice da raiz. Essa notação especifica tanto a operação de extração da raiz quanto o seu grau.


As propriedades das raízes dependem de o índice ser par ou ímpar.

+ Para \( n \) par, a equação \( x^n = a \) tem solução real apenas se \( a \ge 0 \), caso em que a raiz principal \( \sqrt[n]{a} \) é a solução não negativa.
+ Para \( n \) ímpar, a equação \( x^n = a \) tem exatamente uma solução real para todo número real \( a \), de modo que a função \( a \mapsto \sqrt[n]{a} \) está definida para todo \( a \in \mathbb{R} \).

> Por exemplo, como \( 2^3 = 8 \), segue que \( \sqrt[3]{8} = 2 \), pois 2 é o único número real cujo cubo é igual a 8. De modo mais geral, extrair a raiz \( n \)-ésima é a operação inversa de elevar um número à \( n \)-ésima potência. Resolver a equação \( x^n = a \) é, portanto, equivalente a aplicar a raiz \( n \)-ésima a \( a \).

Radicais como \( \sqrt{2} \), \( \sqrt{3} \) e \( \sqrt{5} \) são classificados como números irracionais porque não podem ser expressos como frações exatas de dois inteiros.

Suas expansões decimais são infinitas e não periódicas, sem qualquer padrão previsível. Nenhum número racional elevado ao quadrado resulta em 2, 3 ou 5. Esses valores, no entanto, ocupam posições precisas na reta numérica real, intercalados entre os números racionais, sem lacunas.


Formalmente, se \( a \in \mathbb{N} \) não é um quadrado perfeito, então \( \sqrt{a} \notin \mathbb{Q} \).


![A reta numérica real ilustrando a distribuição dos números naturais, inteiros, racionais e irracionais.](/diagrams/algebrica/radicals-1.svg)

> As raízes quadradas nem sempre são irracionais. A raiz quadrada de um quadrado perfeito, como 4 ou 9, é racional. Em contrapartida, a raiz quadrada de um número que não é quadrado perfeito, como 2 ou 5, é irracional porque não pode ser expressa como uma fração.

## Por que \( \sqrt{2} \) é irracional?

Para provar que \( \sqrt{2} \) não é um número racional, considere uma prova por contradição. Suponha que \( \sqrt{2} \) seja racional. Então ele pode ser expresso como uma fração de dois inteiros na forma irredutível, em que \( a, b \in \mathbb{Z} \), \( b \neq 0 \), e \( \gcd(a,b) = 1 \):

\[ \sqrt{2} = \frac{a}{b} \]

> \( \gcd(a,b) \) denota o máximo divisor comum de \( a \) e \( b \), que é o maior inteiro positivo que divide ambos os números. A condição \( \gcd(a,b) = 1 \) indica que \( a \) e \( b \) são primos entre si, ou seja, não compartilham divisores comuns além de 1. Assim, a fração \( a/b \) já está na forma irredutível.


Elevando ambos os lados ao quadrado:
\[
2 = \frac{a^2}{b^2} \to a^2 = 2b^2
\]

Isso implica que \( a^2 \) é par, o que significa que \( a \) também deve ser par. Assim, podemos escrever \( a = 2k \) para algum inteiro \( k \). Substituindo de volta:
\[
(2k)^2 = 2b^2 \to 4k^2 = 2b^2 \to b^2 = 2k^2
\]


Isso significa que \( b^2 \) também é par, então \( b \) também deve ser par. Mas se tanto \( a \) quanto \( b \) são pares, eles compartilham um fator comum que é 2, o que contradiz nossa suposição inicial de que \( \dfrac{a}{b} \) está na forma irredutível. Isso significa que \(\sqrt{2}\) é irracional.

## Potências com expoentes racionais

A conexão entre radicais e potências torna-se explícita quando o expoente é um número racional. Para \( a \in \mathbb{R}^+ \) e \( n \in \mathbb{N} \) com \( n \ge 1 \), a raiz \( n \)-ésima de \( a \) é equivalentemente escrita como:

\[
\sqrt[n]{a} = a^{\frac{1}{n}}
\]

De modo mais geral, para \( m \in \mathbb{Z} \), um radical cujo radicando está elevado a uma potência inteira corresponde a uma potência com expoente racional \( \frac{m}{n} \):

\[
\sqrt[n]{a^m} = a^{\frac{m}{n}}
\]

Essa representação não é apenas uma conveniência de notação. Como os radicais são potências com expoentes racionais, todas as regras padrão de potenciação se estendem a eles sem modificação. Para \( a,\ b \in \mathbb{R}^+ \) e \( \frac{m}{n},\ \frac{p}{q} \in \mathbb{Q} \):

\[
\begin{align}
a^{\frac{m}{n}} \cdot a^{\frac{p}{q}} &= a^{\frac{m}{n}+\frac{p}{q}} \\[6pt]
\dfrac{a^{\frac{m}{n}}}{a^{\frac{p}{q}}} &= a^{\frac{m}{n}-\frac{p}{q}} \\[6pt]
\left(a^{\frac{m}{n}}\right)^{\frac{p}{q}} &= a^{\frac{m}{n} \cdot \frac{p}{q}}
\end{align}
\]

Por exemplo, \( \sqrt{a^3} = a^{\frac{3}{2}} \), \( \sqrt[3]{a^2} = a^{\frac{2}{3}} \) e \( \sqrt[4]{a} = a^{\frac{1}{4}} \).


## Propriedades

As identidades a seguir regem a manipulação de radicais. Cada propriedade é enunciada com as condições sobre o radicando e o índice necessárias para que a expressão permaneça bem definida nos números reais; essas condições dependem, em particular, de o índice ser par ou ímpar.

Para \( a \ge 0 \), \( n \in \mathbb{N} \) com \( n \ge 1 \), e \( m \in \mathbb{Z} \), todo radical pode ser escrito como uma potência com expoente racional:

\[
\sqrt[n]{a^m} = a^{\frac{m}{n}}
\]

Se \( n \) é par, a condição \( a \ge 0 \) é necessária para permanecer nos números reais.


Para \( n \in \mathbb{N} \) com \( n \ge 2 \), a raiz \( n \)-ésima se distribui sobre a multiplicação e a divisão:

\[
\sqrt[n]{ab} = \sqrt[n]{a}\ \sqrt[n]{b}
\]

\[
\frac{\sqrt[n]{a}}{\sqrt[n]{b}} = \sqrt[n]{\frac{a}{b}}
\]

Se \( n \) é par, a regra do produto exige \( a \ge 0 \) e \( b \ge 0 \), e a regra do quociente exige \( a \ge 0 \) e \( b > 0 \), para permanecer nos números reais. Se \( n \) é ímpar, ambas as identidades valem para todos os valores reais admissíveis: quaisquer \( a,\ b \in \mathbb{R} \) para o produto, e quaisquer \( a \in \mathbb{R} \), \( b \in \mathbb{R} \setminus \{0\} \) para o quociente.


Para \( a \ge 0 \), \( n \in \mathbb{N} \) com \( n \ge 1 \), e \( m \in \mathbb{Z} \), elevar um radical a uma potência inteira é equivalente a elevar o radicando a essa potência e depois extrair a raiz:

\[
\left(\sqrt[n]{a}\right)^m = \sqrt[n]{a^m}
\]

Se \( n \) é par, a condição \( a \ge 0 \) é necessária para permanecer nos números reais.


Seja \( k \in \mathbb{N} \) com \( k \ge 1 \). Multiplicar tanto o índice da raiz quanto o expoente do radicando pelo mesmo inteiro positivo \( k \) não altera o valor do radical:

\[
\sqrt[n]{a^m} = \sqrt[nk]{a^{mk}}
\]

Essa identidade permite reduzir o índice de um radical à sua forma mais simples. Por exemplo, \( \sqrt[4]{a^2} = \sqrt[2]{a} = \sqrt{a} \), obtido dividindo ambos os expoentes por 2. Se \( n \) é par, aplica-se a condição \( a \ge 0 \).


Para \( a \ge 0 \) e \( m,\ n \in \mathbb{N} \) com \( m,\ n \ge 1 \), um radical aninhado se reduz a um único radical cujo índice é o produto dos dois índices:

\[
\sqrt[m]{\sqrt[n]{a}} = \sqrt[mn]{a}
\]

Se \( m \) ou \( n \) é par, a condição \( a \ge 0 \) é necessária para permanecer nos números reais. Se tanto \( m \) quanto \( n \) são ímpares, a identidade vale para todo \( a \in \mathbb{R} \).


Um radical \( \sqrt[n]{a^m} \) pode ser simplificado quando \( m \ge n \) decompondo o expoente como \( m = nq+r \), em que \( q \) é o quociente e \( 0 \le r < n \) é o resto da divisão de \( m \) por \( n \). O fator \( a^q \) pode então ser extraído do radical:

\[
\sqrt[n]{a^m} = \sqrt[n]{a^{nq+r}} = a^q\ \sqrt[n]{a^r}
\]

Por exemplo, \( \sqrt{a^5} = \sqrt{a^4 \cdot a} = a^2\sqrt{a} \), pois \( 5 = 2 \cdot 2+1 \). De modo semelhante, \( \sqrt[3]{a^7} = a^2\ \sqrt[3]{a} \), pois \( 7 = 3 \cdot 2+1 \). A condição \( a \ge 0 \) se aplica quando o índice é par.


Dois radicais são ditos semelhantes se compartilham o mesmo índice e o mesmo radicando. Radicais semelhantes podem ser somados e subtraídos combinando seus coeficientes, da mesma forma que termos semelhantes em um polinômio:

\[
p\ \sqrt[n]{a}+q\ \sqrt[n]{a} = (p+q)\ \sqrt[n]{a}
\]

Por exemplo:
\[ 3\sqrt{2}+5\sqrt{2} = 8\sqrt{2} \]
\[ 7\sqrt[3]{5}-2\sqrt[3]{5} = 5\sqrt[3]{5} \]

Radicais com índices diferentes ou radicandos diferentes não são semelhantes e não podem ser combinados dessa forma. Em alguns casos, a simplificação pode revelar que dois radicais são, de fato, semelhantes. Por exemplo:

\[ \sqrt{12}+\sqrt{3} = 2\sqrt{3}+\sqrt{3} = 3\sqrt{3} \]

pois:

\[ \sqrt{12} = \sqrt{4 \cdot 3} = 2\sqrt{3} \]

## Exemplo 1

Simplifique a expressão a seguir e escreva o resultado na forma de radical:

\[
\frac{\sqrt{a}}{\sqrt[3]{a}}
\]

Convertendo cada radical em uma potência com expoente racional:

\[
\sqrt{a} = a^{\frac{1}{2}} \qquad \sqrt[3]{a} = a^{\frac{1}{3}}
\]

Aplicando a regra do quociente para potências:

\[
\frac{a^{\frac{1}{2}}}{a^{\frac{1}{3}}} = a^{\frac{1}{2}-\frac{1}{3}} = a^{\frac{1}{6}}
\]

Portanto, obtemos:

\[
\frac{\sqrt{a}}{\sqrt[3]{a}} = \sqrt[6]{a}
\]


## Racionalização do denominador

Uma expressão que contém um radical no denominador é geralmente reescrita em uma forma equivalente na qual o denominador não tem radicais. Esse processo é chamado de racionalização do denominador e se baseia em multiplicar numerador e denominador por uma expressão escolhida adequadamente, sem alterar o valor da fração. Quando o denominador é um único radical \( \sqrt[n]{a^m} \), o objetivo é completar o expoente de \( a \) dentro do radical até um múltiplo de \( n \). Multiplicar numerador e denominador por \( \sqrt[n]{a^{n-m}} \) resulta em um inteiro no denominador:

\[
\frac{1}{\sqrt[n]{a^m}} \cdot \frac{\sqrt[n]{a^{n-m}}}{\sqrt[n]{a^{n-m}}} = \frac{\sqrt[n]{a^{n-m}}}{\sqrt[n]{a^n}} = \frac{\sqrt[n]{a^{n-m}}}{a}
\]

O caso mais comum é \( n = 2 \) e \( m = 1 \), em que o denominador é uma raiz quadrada:

\[
\frac{1}{\sqrt{a}} \cdot \frac{\sqrt{a}}{\sqrt{a}} = \frac{\sqrt{a}}{a}
\]

Quando o denominador tem a forma \( \sqrt{a}+\sqrt{b} \) ou \( \sqrt{a}-\sqrt{b} \), multiplicar pela expressão conjugada elimina os radicais aplicando a identidade da diferença de quadrados \( (x+y)(x-y) = x^2-y^2 \):

\[
\frac{1}{\sqrt{a}+\sqrt{b}} \cdot \frac{\sqrt{a}-\sqrt{b}}{\sqrt{a}-\sqrt{b}} = \frac{\sqrt{a}-\sqrt{b}}{a-b} \qquad a \ne b,\; a,b \ge 0
\]

Por exemplo:

\[
\begin{align}
\frac{1}{\sqrt{3}+\sqrt{2}} &= \frac{\sqrt{3}-\sqrt{2}}{(\sqrt{3})^2-(\sqrt{2})^2} \\[6pt]
&= \frac{\sqrt{3}-\sqrt{2}}{3-2} \\[6pt]
&= \sqrt{3}-\sqrt{2}
\end{align}
\]

## Exemplo 2

A racionalização também pode ser aplicada ao numerador quando isso simplifica uma expressão. Considere o seguinte limite, que surge naturalmente na definição da derivada:

\[
\lim_{h \to 0} \frac{\sqrt{x+h}-\sqrt{x}}{h}
\]

A substituição direta de \( h = 0 \) resulta na forma indeterminada \( \frac{0}{0} \). Para resolver isso, multiplique numerador e denominador pelo conjugado do numerador:

\[
\begin{align}
\frac{\sqrt{x+h}-\sqrt{x}}{h} &= \frac{\sqrt{x+h}-\sqrt{x}}{h} \cdot \frac{\sqrt{x+h}+\sqrt{x}}{\sqrt{x+h}+\sqrt{x}} \\[6pt]
&= \frac{(x+h)-x}{h\left(\sqrt{x+h}+\sqrt{x}\right)} \\[6pt]
&= \frac{h}{h\left(\sqrt{x+h}+\sqrt{x}\right)} \\[6pt]
&= \frac{1}{\sqrt{x+h}+\sqrt{x}}
\end{align}
\]

Tomando o limite quando \( h \to 0 \):

\[
\lim_{h \to 0} \frac{1}{\sqrt{x+h}+\sqrt{x}} = \frac{1}{2\sqrt{x}}
\]


> Esse resultado é a derivada de \( \sqrt{x} \), obtida aqui sem recorrer à regra geral da potência.

## Construção geométrica do segmento \(\sqrt{a}\)

A raiz quadrada \(\sqrt{a}\) é mais do que um número: ela pode ser construída como um segmento usando apenas compasso e régua. Esse método transforma uma ideia algébrica em uma forma geométrica, revelando a profunda conexão entre números e figuras. Dado um segmento de comprimento \(a\), siga estes passos:

+ Trace um segmento \(AB\) de comprimento \(a\).
+ Prolongue o segmento para a esquerda em 1 unidade. Seja o ponto \(C\) tal que \(CA = 1\). Agora \(CB = a + 1\).
+ Trace uma semicircunferência com diâmetro \(CB\).
+ A partir do ponto \(A\), trace uma perpendicular a \(CB\), intersectando a semicircunferência no ponto \(D\).
+ O segmento \(AD\) tem comprimento \(\sqrt{a}\).

De fato, no triângulo retângulo \(\triangle DAB\), o segmento \(AD\) é a altura do ponto \(A\) até a hipotenusa \(CB\). Segundo o teorema de Euclides sobre triângulos retângulos, a altura é a média geométrica entre os dois segmentos em que ela divide a hipotenusa. Ou seja:

\[
\frac{AC}{AD} = \frac{AD}{AB}
\]

Multiplicando ambos os lados por \(AD\), obtemos:

\[
AD^2 = AB \cdot AC
\]

Como \(AC = 1\) e \(AB = a\), encontramos:

\[
AD^2 = a \cdot 1 = a
\quad \rightarrow \quad
AD = \sqrt{a}
\]

Isso completa a construção: o segmento \(AD\) tem comprimento exatamente igual a \(\sqrt{a}\).

![Construção geométrica de √a: prolongue um segmento em 1 unidade, trace uma semicircunferência e obtenha √a a partir do segmento perpendicular.](/diagrams/algebrica/radicals-2.svg)
