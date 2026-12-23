# Equações polinomiais


## Definição

Uma equação polinomial é uma equação em que um dos lados consiste em uma expressão polinomial e o outro é zero. A forma geral de tal equação é a seguinte:

\[
a_n x^n + a_{n-1} x^{n-1} + \cdots + a_1 x + a_0 = 0
\]

Nessa expressão:

+ \(n\) é um número inteiro não negativo chamado de grau da equação.
+ Os coeficientes \(a_0, a_1, \ldots, a_n\) são números reais ou complexos.
+ Supõe-se que o coeficiente líder \(a_n\) seja diferente de zero.
+ A incógnita \(x\) é a variável para a qual se busca uma solução.

Um valor \(x_0\) que satisfaz a equação é chamado de raiz, ou solução, da equação polinomial.

## Grau e classificação

O grau de uma equação polinomial determina boa parte de seu comportamento e governa quantas soluções se pode esperar encontrar. Uma equação polinomial de grau um é chamada de equação linear. Sua forma geral é a seguinte:

\[
a_1 x + a_0 = 0
\]

Como \(a_1 \neq 0\), essa equação tem exatamente uma solução real, obtida isolando-se \(x\).

\[
x = -\frac{a_0}{a_1}
\]

Uma equação polinomial de grau dois é chamada de equação do 2º grau. Sua forma geral é a seguinte:

\[
a_2 x^2 + a_1 x + a_0 = 0
\]

As soluções de uma equação do 2º grau são descritas pela fórmula de Bhaskara, que as expressa em termos do discriminante \(\Delta = a_1^2 - 4 a_2 a_0\). Uma equação polinomial de grau três é chamada de equação cúbica, e uma de grau quatro é chamada de equação quártica.

> Acima do grau quatro, as equações são geralmente referidas por seu grau numérico: equações de grau cinco, equações de grau seis, e assim por diante.

## O teorema fundamental da álgebra

A existência e a contagem das raízes de uma equação polinomial são regidas pelo Teorema Fundamental da Álgebra, que garante que toda equação polinomial de grau \(n \geq 1\) com coeficientes complexos tem exatamente \(n\) raízes em \(\mathbb{C}\), contadas com multiplicidade.

As implicações desse teorema, incluindo a fatoração em fatores lineares sobre \(\mathbb{C}\) e a estrutura de pares conjugados das raízes complexas de polinômios reais, são discutidas no verbete sobre raízes de um polinômio.

## Multiplicidade das raízes

Diz-se que uma raiz \(x_0\) tem multiplicidade \(m\) se o fator \((x - x_0)^m\) divide o polinômio, mas \((x - x_0)^{m+1}\) não.

+ Uma raiz de multiplicidade um é chamada de raiz simples.
+ Uma raiz de multiplicidade dois é chamada de raiz dupla, e assim por diante.

A multiplicidade de uma raiz tem uma interpretação geométrica: uma raiz simples corresponde a um cruzamento transversal do gráfico do polinômio com o eixo horizontal, enquanto uma raiz de multiplicidade par corresponde a um ponto de tangência em que o gráfico toca, mas não cruza, o eixo.

## Teorema das raízes racionais

Quando os coeficientes de uma equação polinomial são inteiros, é possível identificar todos os candidatos a raízes racionais sem resolver a equação diretamente. Suponha que a equação seja a seguinte.

\[
a_n x^n + a_{n-1} x^{n-1} + \cdots + a_1 x + a_0 = 0
\]

Se \(x = p/q\) é uma raiz racional expressa na forma irredutível, então \(p\) deve ser um divisor do termo constante \(a_0\) e \(q\) deve ser um divisor do coeficiente líder \(a_n\). Esse resultado, conhecido como Teorema das Raízes Racionais, reduz a busca por soluções racionais a uma lista finita de candidatos. Como ilustração, considere a seguinte equação.

\[
2x^3 - 3x^2 - 11x + 6 = 0
\]

Os divisores do termo constante 6 são \(\pm 1, \pm 2, \pm 3, \pm 6\), e os divisores do coeficiente líder 2 são \(\pm 1, \pm 2\). Os candidatos a raízes racionais são, portanto, todas as frações da forma \(p/q\) extraídas desses dois conjuntos. Testando \(x = 3\) por substituição direta, obtém-se o seguinte.

\[
2(27) - 3(9) - 11(3) + 6 = 54 - 27 - 33 + 6 = 0
\]

Como \(x = 3\) é uma raiz, o fator \((x - 3)\) divide o polinômio. Efetuando a divisão, obtém-se a seguinte fatoração.

\[
2x^3 - 3x^2 - 11x + 6 = (x - 3)(2x^2 + 3x - 2)
\]

A equação do 2º grau residual \(2x^2 + 3x - 2\) pode ser fatorada como \((2x - 1)(x + 2)\), resultando na fatoração completa.

\[
2x^3 - 3x^2 - 11x + 6 = (x - 3)(2x - 1)(x + 2)
\]

As três raízes reais são, portanto, \(x = 3\), \(x = 1/2\) e \(x = -2\).


## Relações de Girard

Os coeficientes de uma equação polinomial não são independentes de suas raízes: eles se relacionam com elas por meio de um conjunto de identidades conhecidas como relações de Girard. Para uma equação polinomial mônica de grau \(n\) com raízes \(x_1, x_2, \ldots, x_n\), essas identidades assumem a seguinte forma.

\[
\begin{align}
x_1 + x_2 + \cdots + x_n &= -c_{n-1} \\\\[6pt]
\sum_{i < j} x_i x_j &= c_{n-2} \\\\[6pt]
&\vdots \\\\[6pt]
x_1 x_2 \cdots x_n &= (-1)^n c_0
\end{align}
\]

Em outras palavras, cada coeficiente é um polinômio simétrico elementar nas raízes. A dedução e uma discussão detalhada do caso quadrático são apresentadas no verbete sobre trinômios.

## Redução a uma equação polinomial

Muitas equações que não parecem polinomiais à primeira vista podem ser reduzidas à forma polinomial por meio de manipulação algébrica, após o que os métodos discutidos neste verbete se aplicam diretamente. Uma equação racional como a seguinte

\[
x + \frac{1}{x} = 3
\]

torna-se polinomial ao multiplicar ambos os lados por \(x\), resultando em \(x^2 - 3x + 1 = 0\). Uma equação irracional como:

\[
\sqrt{x + 1} + x = 5
\]

torna-se polinomial após isolar o radical e elevar ambos os lados ao quadrado. Isolando o radical, obtém-se o seguinte.

\[
\sqrt{x + 1} = 5 - x
\]

Elevando ambos os lados ao quadrado, obtém-se o seguinte:

\[
x + 1 = (5 - x)^2 = 25 - 10x + x^2
\]

Reorganizando, obtém-se a equação do 2º grau:

\[
x^2 - 11x + 24 = 0
\]

cujas soluções são \(x = 3\) e \(x = 8\). Substituindo de volta na equação original, \(x = 3\) a satisfaz, enquanto \(x = 8\) não a satisfaz, pois:

\[\sqrt{9} + 8 = 11 \neq 5\]

O valor \(x = 8\) é uma solução estranha introduzida pela etapa de elevar ao quadrado.

Em ambos os casos, a redução introduz restrições que devem ser verificadas: multiplicar por \(x\) exige \(x \neq 0\), e elevar ao quadrado pode introduzir soluções estranhas que não satisfazem a equação original.

A técnica de redução e a verificação das soluções são tratadas em detalhe nos verbetes sobre equações racionais e equações irracionais.

## Resolubilidade por radicais

Para equações polinomiais de grau até quatro, são conhecidas fórmulas explícitas que expressam as raízes em termos dos coeficientes por meio de operações aritméticas e radicais. A fórmula de Bhaskara cuida do grau dois. Fórmulas análogas, porém consideravelmente mais complicadas, devidas a Cardano e Ferrari, cuidam dos graus três e quatro, respectivamente.

Para grau cinco e além, não existe tal fórmula geral. Esse resultado, estabelecido rigorosamente por Abel e Ruffini e colocado dentro de um arcabouço teórico definitivo por Galois, é um dos teoremas marcantes da álgebra moderna.

O grupo de Galois de um polinômio geral de grau cinco ou superior não é solúvel, o que descarta qualquer solução expressável apenas por radicais. Equações particulares de grau elevado ainda podem ser solúveis por radicais se seu grupo de Galois for solúvel, mas nenhuma fórmula universal desse tipo pode existir.


Para apreciar o que isso significa concretamente, considere esta equação:

\[
x^5 - 1 = 0
\]

A equação se fatora como:
\[(x - 1)(x^4 + x^3 + x^2 + x + 1) = 0\]

e suas cinco raízes são as raízes quintas da unidade, que podem ser escritas explicitamente em termos de radicais e valores trigonométricos.


Agora considere a seguinte equação:

\[
x^5 - x - 1 = 0
\]

Essa equação não tem tal forma fechada. Sua raiz real não pode ser expressa por nenhuma combinação finita de operações aritméticas e radicais aplicados aos coeficientes. Ambas as equações têm grau cinco, mas suas estruturas algébricas diferem de uma maneira que determina se uma fórmula com radicais é possível.

## Métodos numéricos

Quando uma solução analítica não está disponível ou é impraticável, as equações polinomiais são tipicamente resolvidas por métodos numéricos. O mais amplamente utilizado deles é o método de Newton, que gera aproximações sucessivas para uma raiz iterando a seguinte regra de atualização:

\[
x_{k+1} = x_k - \frac{p(x_k)}{p'(x_k)}
\]

Partindo de uma estimativa inicial \(x_0\) suficientemente próxima de uma raiz simples, a sequência \((x_k)\) converge quadraticamente para essa raiz, o que significa que o número de casas decimais corretas aproximadamente dobra a cada iteração. Outros métodos, como o método da bisseção e o método de Brent, sacrificam a velocidade em favor de uma convergência garantida e são preferidos quando a robustez é prioridade.
