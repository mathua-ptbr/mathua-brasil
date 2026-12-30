# Integral de Funções Racionais


## Integração de funções racionais com divisão de polinômios

Uma função racional é o quociente de dois polinômios, e a integral indefinida correspondente assume a forma geral:

\[
\int \frac{N(x)}{D(x)} \, dx
\]

em que \(N(x)\) e \(D(x)\) são polinômios com coeficientes reais, e \(D(x)\) não é identicamente nulo. A estratégia para calcular uma integral desse tipo depende da relação entre os graus do numerador e do denominador. Começamos examinando o caso em que o grau de \(N(x)\) é maior ou igual ao grau de \(D(x)\).


A partir das propriedades gerais dos polinômios, sabemos que é sempre possível realizar a divisão de um polinômio \(N(x)\) por um polinômio não nulo \(D(x)\). O resultado dessa operação é composto por dois polinômios:

- Um polinômio quociente \( Q(x) \).  
- Um polinômio resto \( R(x) \), em que o grau de \( R(x) \) é estritamente menor que o grau de \( D(x) \).

Esse processo nos leva a obter um polinômio na forma:
\[N(x) = Q(x) D(x) + R(x) \]

Dividindo ambos os lados por \(D(x)\), obtemos:
\[\frac{N(x)}{D(x)} = Q(x) + \frac{R(x)}{D(x)} \]

Se calcularmos a integral, obtemos:
\[\int\frac{N(x)}{D(x)}\,dx = \int Q(x)\,dx + \int \frac{R(x)}{D(x)}\,dx \]


O que orienta a escolha do método é a comparação entre os graus do numerador e 
do denominador. Se \(\deg N(x) \geq \deg D(x)\), a função racional é imprópria e 
deve primeiro ser reduzida por meio da divisão longa de polinômios. Somente após esse passo preliminar a 
integral assume uma forma administrável.

Se, por outro lado, \(\deg N(x) < \deg D(x)\), a função racional já é própria, e 
a atenção se volta para a fatoração do denominador. Sua estrutura algébrica determina 
a técnica:

+ quando o denominador é um único fator linear, uma substituição simples geralmente resolve a integral imediatamente;
+ quando ele se decompõe em fatores lineares distintos, a decomposição em frações parciais converte a expressão em uma soma de termos elementares;
+ quando um fator linear é repetido, cada potência desse fator gera seu próprio termo na decomposição, formando uma pequena hierarquia de frações;
+ quando há um fator quadrático irredutível presente, o caminho passa por completar o quadrado e leva naturalmente a um termo de arco-tangente.

> Uma vez que a função racional foi reduzida ao caso próprio, o denominador governa toda a estratégia. Sua fatoração sobre os números reais determina a estrutura da decomposição em frações parciais. A integração então se torna uma redução sistemática a primitivas logarítmicas e trigonométricas inversas.

## Exemplo 1

Vamos calcular a integral da função racional:

\[
\int \frac{x^3 + x + 1}{x^2 + 1} \, dx
\]

Primeiro, procedemos com a divisão entre o numerador e o denominador, obtendo:

\[
\begin{array}{rrrr|ll}
+x^3 & +0x^2 & +x & +1 & \,+x^2 + 1 & \\[6pt]
-x^3 & & -x & & \,+x & \\[6pt]
\hline
& & & +1 & &
\end{array}
\]

Da divisão, obtemos:

\[
Q(x) = x \qquad R(x) = 1
\]

> Para saber mais sobre o método de divisão de dois polinômios, consulte a seção relevante sobre polinômios.


Podemos reescrever nossa integral como:

\[
\int \frac{x^3 + x + 1}{x^2 + 1} \, dx = \int x \, dx + \int \frac{1}{x^2 + 1} \, dx
\]

Resolvendo a integral, obtemos:

\[\frac{x^2}{2} + \arctan(x) + c\]

## Integrais com denominadores lineares

O caso mais simples de uma função racional própria ocorre quando o denominador é um polinômio de grau um. A integral então assume a forma:

\[
\int \frac{c}{ax + b} \, dx
\]

em que \(a\), \(b\) e \(c\) são constantes reais com \(a \neq 0\). O numerador é uma constante, e a condição de grau \(\deg N(x) < \deg D(x)\) é automaticamente satisfeita.

Uma integral desse tipo é resolvida pelo método de substituição. Fazendo \(t = ax + b\), temos \(dt = a \, dx\), e a integral se torna:

\[
\int \frac{c}{ax + b} \, dx = \frac{c}{a} \int \frac{1}{t} \, dt = \frac{c}{a} \ln|t| + k
\]

Retornando à variável original, obtemos a fórmula geral:

\[
\int \frac{c}{ax + b} \, dx = \frac{c}{a} \ln|ax + b| + k
\]

O valor absoluto é essencial, pois a expressão linear \(ax + b\) muda de sinal em \(x = -b/a\) e o logaritmo natural é definido apenas para argumentos positivos. A fórmula vale em qualquer intervalo que não contenha esse ponto, onde o integrando é contínuo. Esse caso também serve como bloco de construção para a situação mais geral. Uma vez que uma função racional própria tenha sido decomposta em frações parciais, todo termo cujo denominador é um fator linear simples se reduz a uma integral da forma considerada aqui. A primitiva logarítmica obtida acima, portanto, aparece repetidamente no restante da discussão.

## Exemplo 2

Vamos calcular a integral da função racional:

\[
\int \frac{2}{6x + 1} \, dx
\]


Aplicamos a substituição \(t = 6x + 1\). Derivando ambos os lados em relação a \(x\), temos:

\[
\frac{dt}{dx} = 6 \quad \Rightarrow \quad dx = \frac{dt}{6}
\]

Substituindo essas expressões na integral, obtemos:

\[
\int \frac{2}{6x + 1} \, dx = \int \frac{2}{t} \cdot \frac{dt}{6} = \frac{1}{3} \int \frac{1}{t} \, dt
\]

A integral restante é uma das formas elementares recordadas entre as integrais indefinidas, e sua primitiva é o logaritmo natural do valor absoluto de \(t\). Temos, portanto:

\[
\frac{1}{3} \int \frac{1}{t} \, dt = \frac{1}{3} \ln|t| + c
\]


Retornando à variável original pela substituição \(t = 6x + 1\), obtemos o resultado final:

\[
\frac{1}{3} \ln|6x + 1| + c
\]

## Decomposição em frações parciais 

Em muitas situações, a integral de uma função racional não pode ser calculada diretamente por inspeção. Mesmo quando a expressão parece relativamente simples, manipulações algébricas podem não revelar uma primitiva imediata. Nesses casos, o método de decomposição em frações parciais fornece uma maneira sistemática de reescrever a função como uma soma de termos elementares cujas integrais são bem conhecidas. Ao decompor a função racional em componentes mais simples, obtemos uma representação muito mais adequada para a integração. Para ilustrar a ideia em um contexto diferente dos exemplos anteriores, considere a integral:

\[
\int \frac{7x + 13}{(x - 1)(3x + 2)} \, dx
\]

À primeira vista, a estrutura dessa expressão não sugere uma primitiva óbvia. No entanto, uma vez que decompomos o integrando em frações parciais, o cálculo se torna direto. Começamos escrevendo

\[ \tag{1}
\frac{7x + 13}{(x - 1)(3x + 2)} =
\frac{A}{x - 1} + \frac{B}{3x + 2}
\]

Multiplicando ambos os lados por \((x - 1)(3x + 2)\), obtemos a identidade:

\[
7x + 13 = A(3x + 2) + B(x - 1)
\]

o que nos permite determinar os coeficientes \(A\) e \(B\). Calculando nos valores convenientes \(x = 1\) e \(x = -2/3\), obtemos:

\[
A = 4 \qquad B = -5
\]

Assim, substituindo os valores obtidos na identidade 1, obtemos:

\[
\frac{7x + 13}{(x - 1)(3x + 2)} = \frac{4}{x - 1} - \frac{5}{3x + 2}
\]

Nesse ponto, a integral se torna:

\[
\int \left( \frac{4}{x - 1} - \frac{5}{3x + 2} \right) dx
\]

e, pela linearidade da integral, podemos tratar cada termo separadamente:

\[
4 \int \frac{1}{x - 1} \, dx
\]
\[
5 \int \frac{1}{3x + 2} \, dx
\]

Ambas as integrais se reduzem a formas logarítmicas elementares:

\[
4 \ln|x - 1| + c_1
\]
\[
\frac{5}{3} \ln|3x + 2| + c_2
\]

Combinando as constantes e simplificando, obtemos a primitiva:

\[
4 \ln|x - 1| -\frac{5}{3} \ln|3x + 2| + c
\]

> Este exemplo mostra como uma função racional que inicialmente não apresenta um caminho claro para a integração se torna totalmente tratável uma vez reescrita em frações parciais. O método transforma a integral em uma coleção de formas padrão, tornando o cálculo tanto sistemático quanto transparente.

## Fatores lineares repetidos

Quando o denominador de uma função racional contém um fator linear elevado a uma potência maior que um, a decomposição em frações parciais exige um ajuste estrutural. Um único termo da forma \(\frac{A}{x - r}\) não é mais suficiente para capturar o comportamento da função próximo à raiz repetida. Cada potência do fator deve contribuir com seu próprio termo na decomposição.

Se o denominador contém o fator \((x - r)^k\), a contribuição correspondente para a decomposição em frações parciais é:

\[
\frac{A_1}{x - r} + \frac{A_2}{(x - r)^2} + \dots + \frac{A_k}{(x - r)^k}
\]

Cada numerador é uma constante, e os denominadores percorrem todas as potências de \((x - r)\) desde a primeira até a multiplicidade \(k\). Omitir qualquer um desses termos tornaria, em geral, o sistema de equações para os coeficientes inconsistente.

Uma vez que a decomposição foi escrita, a integração prossegue termo a termo. A primeira contribuição produz um logaritmo, enquanto todo termo da forma \(\frac{A_j}{(x - r)^j}\) com \(j \geq 2\) se integra a uma potência de \((x - r)\) com expoente negativo. Mais precisamente:

\[
\int \frac{1}{(x - r)^j} \, dx = \frac{(x - r)^{1 - j}}{1 - j} + c \qquad (j \geq 2)
\]

O termo logarítmico, portanto, aparece apenas uma vez, associado à potência simples, enquanto as potências mais altas contribuem com expressões racionais sem logaritmos.

## Exemplo 3

Considere a integral:

\[
\int \frac{3x + 1}{(x - 1)^2 (x + 2)} \, dx
\]

O denominador contém o fator \(x - 1\) com multiplicidade dois e o fator simples \(x + 2\). De acordo com a regra geral para fatores lineares repetidos, a decomposição em frações parciais assume a forma:

\[
\frac{3x + 1}{(x - 1)^2 (x + 2)} = \frac{A}{x - 1} + \frac{B}{(x - 1)^2} + \frac{C}{x + 2}
\]

Multiplicando ambos os lados pelo denominador comum \((x - 1)^2 (x + 2)\), obtemos a identidade polinomial:

\[
3x + 1 = A(x - 1)(x + 2) + B(x + 2) + C(x - 1)^2
\]

Para determinar os coeficientes, calculamos a identidade em valores convenientes de \(x\). Substituindo \(x = 1\), eliminamos todo termo que contém o fator \(x - 1\), e a identidade se reduz a \(4 = 3B\). Dessa relação, obtemos:

\[
B = \frac{4}{3}
\]

Substituindo \(x = -2\), eliminamos todo termo que contém o fator \(x + 2\), e a identidade se reduz a \(-5 = 9C\). Dessa relação, obtemos:

\[
C = -\frac{5}{9}
\]

O coeficiente restante \(A\) não pode ser obtido por substituição direta, pois nenhum valor de \(x\) cancela simultaneamente todos os termos que dependem de \(A\). A abordagem padrão nessa situação é comparar os coeficientes da maior potência de \(x\) em ambos os lados da identidade. O lado esquerdo não contém termo em \(x^2\), então seu coeficiente é zero. No lado direito, expandindo os produtos, vemos que o coeficiente de \(x^2\) é \(A + C\). Igualando as duas expressões, obtemos a relação \(A + C = 0\), da qual deduzimos:

\[
A = \frac{5}{9}
\]

Substituindo os valores recém-obtidos na decomposição, temos:

\[
\frac{3x + 1}{(x - 1)^2 (x + 2)} = \frac{5/9}{x - 1} + \frac{4/3}{(x - 1)^2} - \frac{5/9}{x + 2}
\]

A integral agora se divide em três termos, cada um dos quais admite uma primitiva conhecida. Aplicando a linearidade da integral, obtemos:

\[
\frac{5}{9} \int \frac{1}{x - 1} \, dx + \frac{4}{3} \int \frac{1}{(x - 1)^2} \, dx - \frac{5}{9} \int \frac{1}{x + 2} \, dx
\]

A primeira e a terceira integrais produzem primitivas logarítmicas, enquanto a segunda integral produz uma expressão racional com expoente negativo.

Combinando as contribuições, uma primitiva da função racional original é:

\[
\frac{5}{9} \ln|x - 1| - \frac{4}{3} \cdot \frac{1}{x - 1} - \frac{5}{9} \ln|x + 2| + c
\]

A expressão final mostra como as duas potências distintas do fator \(x - 1\) geram primitivas de naturezas diferentes, um logaritmo a partir da potência simples e um termo racional a partir da potência ao quadrado.

> O fator repetido \((x - 1)^2\) contribui com dois termos distintos para a primitiva. Apenas a potência simples produz um logaritmo, enquanto a potência mais alta gera uma expressão racional com expoente negativo. O mesmo padrão se aplica a todo fator linear de multiplicidade maior que um.

## Fatores quadráticos irredutíveis no denominador

Nem todo polinômio se decompõe em fatores lineares sobre os números reais. Uma expressão quadrática \(ax^2 + bx + c\) cujo discriminante satisfaz \(b^2 - 4ac < 0\) não tem raízes reais. Em termos concretos, isso significa que ela não pode ser escrita como \((x - r_1)(x - r_2)\) com \(r_1, r_2 \in \mathbb{R}\). 

Sobre o corpo dos reais, tal quadrática é dita irredutível. Quando um fator desse tipo aparece no denominador de uma função racional, a estratégia para a decomposição em frações parciais muda ligeiramente. No caso linear, cada fator \((x - r)\) dá origem a um termo da forma: 

\[\frac{A}{x - r}\]

Aqui não há raízes reais às quais associar tais termos. A quadrática deve, portanto, permanecer intacta no denominador. Por essa razão, um fator quadrático irredutível \(ax^2 + bx + c\) contribui com um termo da forma:

\[\frac{Ax + B}{ax^2 + bx + c}\]

O numerador deve ter grau estritamente menor que o denominador, e, no caso quadrático, isso significa grau um. Usar apenas uma constante não forneceria flexibilidade suficiente para igualar a função racional original. Uma vez que a decomposição está completa, a integração geralmente prossegue reescrevendo o denominador quadrático por meio do completamento de quadrados. Após uma mudança de variável apropriada, chega-se a uma expressão do tipo:

\[\int \frac{1}{u^2 + a^2} \, du\]

cuja primitiva é

\[\frac{1}{a}\arctan\!\left(\frac{u}{a}\right) + c\]

O aparecimento do arco-tangente reflete a estrutura geométrica codificada na expressão \(u^2 + a^2\), que não pode se anular sobre os números reais e corresponde, analiticamente, à derivada da função arco-tangente.

## Exemplo 4

Considere a seguinte integral:

\[\int \frac{5x^2 + 3x - 2}{(x + 1)(x^2 + 2x + 3)} \, dx\]

O denominador já está escrito como um produto. Um fator, \(x + 1\), é linear. O outro, \(x^2 + 2x + 3\), merece uma análise mais atenta. Seu discriminante é:

\[\Delta = 2^2 - 4 \cdot 1 \cdot 3 = 4 - 12 = -8 < 0\]

portanto, ele não tem zeros reais e é irredutível sobre \(\mathbb{R}\). Isso determina imediatamente a forma da decomposição em frações parciais:

\[\frac{5x^2 + 3x - 2}{(x + 1)(x^2 + 2x + 3)} = \frac{A}{x + 1} + \frac{Bx + C}{x^2 + 2x + 3}\]

Agora eliminamos os denominadores multiplicando ambos os lados por \((x + 1)(x^2 + 2x + 3)\). Isso produz a identidade:

\[5x^2 + 3x - 2 = A(x^2 + 2x + 3) + (Bx + C)(x + 1)\]

Um primeiro passo conveniente é calcular em \(x = -1\). Nesse valor, o segundo termo se anula, e obtemos:

\[5(-1)^2 + 3(-1) - 2 = A\bigl((-1)^2 + 2(-1) + 3\bigr)\]

O lado esquerdo se simplifica para \(5 - 3 - 2 = 0\), enquanto o lado direito se torna \(A(1 - 2 + 3) = 2A\). Logo, \(0 = 2A\), então:

\[A = 0\]

Com \(A = 0\), a identidade se reduz a:

\[5x^2 + 3x - 2 = (Bx + C)(x + 1)\]

Expandindo o lado direito, obtemos:

\[(Bx + C)(x + 1) = Bx^2 + (B + C)x + C\]

Igualando os coeficientes termo a termo, encontramos:

\[B = 5 \qquad B + C = 3\]

Da segunda relação, \(C = -2\). A decomposição, portanto, se reduz a:

\[\frac{5x^2 + 3x - 2}{(x + 1)(x^2 + 2x + 3)} = \frac{5x - 2}{x^2 + 2x + 3}\]

A integral se simplificou consideravelmente:

\[\int \frac{5x - 2}{x^2 + 2x + 3} \, dx\]

Nesse ponto, a estratégia padrão é relacionar o numerador à derivada do denominador. Como:

\[\frac{d}{dx}(x^2 + 2x + 3) = 2x + 2\]

reescrevemos o numerador como uma combinação dessa derivada e de uma constante:

\[5x - 2 = \frac{5}{2}(2x + 2) - 7\]

A integral se divide de acordo:

\[\frac{5}{2} \int \frac{2x + 2}{x^2 + 2x + 3} \, dx - 7 \int \frac{1}{x^2 + 2x + 3} \, dx\]


Primeira parte: aqui o numerador é exatamente a derivada do denominador. Isso produz um logaritmo:

\[\frac{5}{2} \ln|x^2 + 2x + 3|\]

Como a quadrática tem discriminante negativo, ela é sempre positiva, então o valor absoluto não é estritamente necessário, embora mantê-lo não cause prejuízo.


Segunda parte: completamos o quadrado \(x^2 + 2x + 3 = (x + 1)^2 + 2\), assim:

\[-7 \int \frac{1}{(x+1)^2 + 2} \, dx\]

Com a substituição \(u = x + 1\) e \(a^2 = 2\), obtemos

\[-\frac{7}{\sqrt{2}} \arctan\!\left(\frac{x+1}{\sqrt{2}}\right)\]

Reunindo tudo, uma primitiva é:

\[\frac{5}{2} \ln(x^2 + 2x + 3) - \frac{7}{\sqrt{2}} \arctan\!\left(\frac{x+1}{\sqrt{2}}\right) + c\]

> O fator \( x + 1 \) inicialmente parece exigir seu próprio termo na decomposição. No entanto, uma vez calculados os coeficientes, essa contribuição desaparece completamente. Por essa razão, a decomposição completa deve sempre ser escrita: o que parece essencial a princípio pode, no fim, se cancelar.

## Fluxograma

- `Integral a resolver`
  - **SE** \(\deg N(x) \geq \deg D(x)\)
    - _realize a divisão longa de polinômios_
      escreva \(N(x) = Q(x) D(x) + R(x)\) com \(\deg R(x) < \deg D(x)\)
    - _separe a integral_
      \[\int \frac{N(x)}{D(x)}\,dx = \int Q(x)\,dx + \int \frac{R(x)}{D(x)}\,dx\]
    - _recomece com a parte própria_ \(\int \frac{R(x)}{D(x)}\,dx\)
  - `SENÃO SE` \(D(x)\) é um único fator linear \(ax + b\)
    - _aplique a substituição_ \(t = ax + b\)
    - _o resultado é um logaritmo_
      \[\int \frac{c}{ax + b}\,dx = \frac{c}{a}\ln|ax + b| + k\]
  - `SENÃO SE` \(D(x)\) se decompõe em fatores lineares distintos
    - _escreva a decomposição em frações parciais_ um termo \(\frac{A_i}{x - r_i}\) por fator
    - _determine os coeficientes_ por cálculo nas raízes ou por igualdade de coeficientes
    - _integre termo a termo_ cada contribuição é um logaritmo
  - `SENÃO SE` \(D(x)\) contém um fator linear repetido \((x - r)^k\)
    - _expanda a decomposição_ um termo por potência, de \(\frac{A_1}{x - r}\) até \(\frac{A_k}{(x - r)^k}\)
    - _integre termo a termo_ a potência simples produz um logaritmo, as potências mais altas produzem termos racionais
  - `SENÃO SE` \(D(x)\) contém um fator quadrático irredutível \(ax^2 + bx + c\) com \(b^2 - 4ac < 0\)
    - _adicione o termo_ \(\frac{Ax + B}{ax^2 + bx + c}\) à decomposição
    - _separe o numerador_ relacione-o à derivada do denominador e a uma constante aditiva
    - _integre as duas partes_
      a parte da derivada produz um logaritmo
      a parte constante é reduzida por completamento de quadrados e gera um arco-tangente
