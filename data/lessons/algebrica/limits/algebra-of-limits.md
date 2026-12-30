> Conteúdo adaptado de [Algebrica](https://algebrica.org/algebra-of-limits/), CC BY-NC 4.0

## Introdução

A definição de [limite](<../limits/>) oferece um arcabouço para descrever como uma função \(f(x)\) se aproxima de um valor específico nas proximidades de um ponto dado \(x_0\). Essa definição, por si só, não é suficiente para cálculos práticos. Na maioria dos casos, lidamos com limites quando [funções](<../functions>) são somadas, multiplicadas, compostas ou divididas.

A álgebra dos limites consiste em regras operacionais derivadas diretamente da definição formal de limite. Essas regras ilustram a compatibilidade estrutural entre limites e as operações algébricas usuais. Para ilustrar essas regras, supõe-se que \( L \) e \( M \) são [números reais](<../properties-of-real-numbers/>) tais que:

\[\lim_{x \to x_0} f(x) = L \quad \text{e} \quad \lim_{x \to x_0} g(x) = M \]

## Limite de uma soma

Quando duas funções se aproximam de valores finitos nas proximidades de um ponto, a soma das funções se aproxima da soma desses valores. Especificamente, se \( f(x) \) permanece próximo de \( L \) e \( g(x) \) permanece próximo de \( M \), então sua variação combinada permanece próxima de \( L + M \). Formalmente, temos:

\[\lim_{x \to x_0} \big(f(x) + g(x)\big) = L + M \]

Essa propriedade decorre diretamente da definição de limite. Para qualquer tolerância em torno de \( L + M \), os desvios de \( f(x) \) e \( g(x) \) podem ser controlados independentemente para garantir que seu desvio combinado permaneça dentro do limite prescrito. Considere, por exemplo, as seguintes expressões que envolvem [seno](<../sine-function/>) e [funções cosseno](<../cosine-function/>):

\[f(x) = \frac{\sin x}{x} \quad g(x) = \frac{1 - \cos x}{x^2} \]

e suponha que desejamos calcular a soma:

\[\lim_{x \to 0} \big(f(x) + g(x)\big) \]

Nenhuma das funções está definida em \( x = 0 \), o que impede avaliar o limite por substituição direta. No entanto, dois resultados estabelecidos da análise fornecem:

\[\lim_{x \to 0} \frac{\sin x}{x} = 1 \quad \lim_{x \to 0} \frac{1 - \cos x}{x^2} = \frac{1}{2} \]

Pela regra da soma para limites, concluímos: \[\lim_{x \to 0} \big(f(x) + g(x)\big) = 1 + \frac{1}{2} = \frac{3}{2} \]

###### Este exemplo demonstra a utilidade da regra da soma. Em vez de analisar a expressão combinada diretamente, o que exigiria manipulação algébrica substancial, a regra permite decompor o problema em dois limites independentes, cada um dos quais pode ser tratado separadamente.

## Limite de uma diferença

Um argumento semelhante se aplica à subtração. Se duas funções se aproximam de \(L\) e \(M\), então sua diferença se aproxima de \(L - M\). As propriedades algébricas dos números reais garantem que a subtração é consistente com o processo de limite.

\[\lim_{x \to x_0} \big(f(x) - g(x)\big) = L - M \]

A demonstração é análoga à da soma, pois a subtração pode ser interpretada como a adição do inverso aditivo. Por exemplo, considere as funções: \[f(x) = \frac{1 - \cos x}{x^2} \quad g(x) = \frac{\sin^2 x}{2x^2} \] Suponha que desejamos calcular a diferença: \[\lim_{x \to 0} \big(f(x) - g(x)\big) \] Nenhuma das funções está definida em \( x = 0 \), então a substituição direta não está disponível. No entanto, dois resultados conhecidos fornecem:

\[\lim_{x \to 0} \frac{1 - \cos x}{x^2} = \frac{1}{2} \quad \lim_{x \to 0} \frac{\sin^2 x}{2x^2} = \frac{1}{2} \]

O segundo resultado decorre do fato de que \( \lim_{x \to 0} \frac{\sin x}{x} = 1 \). Usando a regra da diferença para limites, encontramos:

\[\lim_{x \to 0} \big(f(x) - g(x)\big) = \frac{1}{2} - \frac{1}{2} = 0 \] À primeira vista, esse resultado não é óbvio a partir da expressão combinada: \[\frac{1 - \cos x}{x^2} - \frac{\sin^2 x}{2x^2} \]

porque cada termo se aproxima de \( \frac{1}{2} \), e encontrar sua diferença exige um trabalho cuidadoso. A regra da diferença, assim como a regra da soma, permite dividir o problema em dois limites mais simples, o que facilita o cálculo.

## Limite de um múltiplo constante

Se uma função se aproxima de um valor \( L \), multiplicá-la por uma constante também multiplicará o limite por essa constante. Isso mostra que os limites se comportam linearmente. Em geral, para qualquer constante real \( c \), temos:

\[\lim_{x \to x_0} c\,f(x) = cL \]

A constante não afeta o limite, mas apenas altera o valor final, escalonando-o. Para analisar esse caso, suponha que queremos encontrar:

\[\lim_{x \to 0} 3 \frac{\ln(1 + x)}{x} \]

A [função logarítmica](<../logarithmic-function/>) não está definida em \( x = 0 \), então não podemos usar substituição direta. No entanto, um resultado bem conhecido da análise nos diz que:

\[\lim_{x \to 0} \frac{\ln(1 + x)}{x} = 1 \]

Usando a regra do múltiplo constante para limites, obtemos:

\[\lim_{x \to 0} 3 \cdot \frac{\ln(1 + x)}{x} = 3 \cdot 1 = 3 \]

## Limite de um produto

Se duas funções se aproximam de certos valores nas proximidades de um ponto, seu produto também se aproxima do produto desses valores. Por exemplo, se \( f(x) \) permanece próximo de \( L \) e \( g(x) \) permanece próximo de \( M \), então seu produto permanece próximo de \( L \cdot M \): \[\lim_{x \to x_0} \big(f(x) \cdot g(x)\big) = L \cdot M \]

A ideia central por trás dessa regra é que ambos os fatores podem ser controlados independentemente nas proximidades de \( x_0 \), e seu efeito combinado permanece limitado. Para ilustrar isso, considere as seguintes funções: \[f(x) = \frac{e^x - 1}{x} \quad g(x) = \frac{\ln(1 + x)}{x} \]

Nenhuma das funções está definida em \( x = 0 \), então a substituição direta não está disponível. No entanto, ambas são limites notáveis cujos valores são conhecidos: \[\lim_{x \to 0} \frac{e^x - 1}{x} = 1 \quad \lim_{x \to 0} \frac{\ln(1 + x)}{x} = 1 \]

Pela regra do produto, podemos agora calcular o limite de seu produto: \[\lim_{x \to 0} \frac{(e^x - 1)\ln(1 + x)}{x^2} = 1 \cdot 1 = 1 \]

## Limite de um quociente

Ao dividir dois ou mais limites, há uma restrição importante a ter em mente. Se \( g(x) \) se aproxima de um valor não nulo \( M \neq 0 \), o quociente se comporta normalmente nas proximidades de \( x_0 \). Mas se o limite do denominador for zero, o resultado pode se tornar imprevisível. Supondo \( M \neq 0 \), temos:

\[\lim_{x \to x_0} \frac{f(x)}{g(x)} = \frac{L}{M} \]

A ideia principal é que, como \( g(x) \) permanece próximo de um número não nulo nas proximidades de \( x_0 \), ele não se aproxima de zero ali. Isso garante que o quociente não dê origem a problemas de divisão por zero nas proximidades de \( x_0 \), e o limite se comporta como esperado. Vamos analisar as seguintes funções para estudar esse caso:

\[f(x) = \frac{e^x - 1}{x} \quad g(x) = \frac{x^2 + 1}{x + 1} \]

Suponha que queremos encontrar o quociente: \[\lim_{x \to 0} \frac{f(x)}{g(x)} \]

A função \( f(x) \) não está definida em \( x = 0 \), então não podemos usar substituição direta para o numerador. No entanto, sabemos que: \[\lim_{x \to 0} \frac{e^x - 1}{x} = 1 \]

Para o denominador, podemos usar substituição direta porque \( g(x) \) está definida em \( x = 0 \): \[\lim_{x \to 0} \frac{x^2 + 1}{x + 1} = \frac{0 + 1}{0 + 1} = 1 \] Como o limite do denominador é \( M = 1 \) e não zero, podemos usar a regra do quociente e obter: \[\lim_{x \to 0} \frac{f(x)}{g(x)} = \frac{1}{1} = 1 \]

###### Este exemplo mostra por que é importante verificar que o limite do denominador não é zero antes de usar a regra do quociente. Neste caso, \( g(x) \) permanece próximo de 1 nas proximidades de \( x = 0 \), então não há risco de divisão por zero.

## Limites de potências e polinômios

Quando temos multiplicação repetida, encontramos limites de potências. Se \(f(x)\) se aproxima de \(L\), então para qualquer inteiro positivo \(n\) temos:

\[\lim_{x \to x_0} (f(x))^n = L^n \]

Essa propriedade significa que você pode encontrar o limite de um [polinômio](<../polynomials/>) substituindo o valor limite no polinômio. Como os polinômios usam apenas somas e produtos, eles seguem as mesmas regras de limites que essas operações. Considere o seguinte limite de função: \[\lim_{x \to 0} \left(\frac{e^x - 1}{x}\right)^4 \]

A função não está definida em \( x = 0 \), então a substituição direta não está disponível. No entanto, como [limite notável](<../remarkable-limits>), sabemos que:

\[\lim_{x \to 0} \frac{e^x - 1}{x} = 1 \]

Se usarmos a regra da potência com \( n = 4 \), obtemos:

\[\lim_{x \to 0} \left(\frac{e^x - 1}{x}\right)^4 = 1^4 = 1 \]

A regra da potência permite evitar expandir a expressão diretamente, o que tornaria o cálculo muito mais difícil. Em vez disso, uma vez conhecido o limite da função base, basta elevar esse valor à potência necessária em um único passo: \[\left(\frac{e^x - 1}{x}\right)^4 \to 1^4 = 1 \]

## Limite de uma composição

Consideramos agora o caso da composição de funções. Dadas duas funções \( \varphi \) e \( f \), sua composição \( \varphi(f(x)) \) consiste em aplicar \( f \) primeiro e depois \( \varphi \) ao resultado. Suponha que:

\[\lim_{x \to x_0} f(x) = L \]

Agora, se \( \varphi \) é contínua em \( L \), o limite pode ser tomado através da função: \[\lim_{x \to x_0} \varphi(f(x)) = \varphi(L) \]

Essa propriedade conecta a álgebra dos limites com a [continuidade](<../continuous-functions/>). A continuidade de \( \varphi \) garante que pequenas variações na entrada nas proximidades de \( L \) produzem pequenas variações na saída. Sem continuidade, essa regra não pode ser garantida.

Por exemplo, considere a seguinte função: \[f(x) = \frac{\ln(1 + x)}{x} \quad \varphi(t) = \sqrt{t} \]

Suponha que queremos encontrar o limite: \[\lim_{x \to 0} \sqrt{\frac{\ln(1 + x)}{x}} \]

A função \( f(x) \) não está definida em \( x = 0 \), então a substituição direta não está disponível. No entanto, este é um dos limites notáveis, e seu valor é conhecido:

\[\lim_{x \to 0} \frac{\ln(1 + x)}{x} = 1 \]

Como \( \varphi(t) = \sqrt{t} \) é contínua em \( t = 1 \), o limite pode ser tomado através da função externa: \[\lim_{x \to 0} \sqrt{\frac{\ln(1 + x)}{x}} = \sqrt{1} = 1 \]

###### Este exemplo mostra que a regra da composição reduz o problema a duas etapas separadas: primeiro identificar o limite da função interna, e depois calcular a função externa nesse valor. Esse procedimento só é justificado se \( \varphi \) é contínua em \( L = 1 \).

## Resumo

|   
---|---  
Soma| \[\lim_{x \to x_0} \big(f(x) + g(x)\big) = L + M \]  
Diferença| \[\lim_{x \to x_0} \big(f(x) - g(x)\big) = L - M \]  
Múltiplo constante| \[\lim_{x \to x_0} c\,f(x) = cL \]  
Produto| \[\lim_{x \to x_0} \big(f(x) \cdot g(x)\big) = L \cdot M \]  
Quociente| \[\lim_{x \to x_0} \frac{f(x)}{g(x)} = \frac{L}{M} \quad M \neq 0 \]  
Potência| \[\lim_{x \to x_0} \big(f(x)\big)^n = L^n \]  
Composição| \[\lim_{x \to x_0} \varphi(f(x)) = \varphi(L) \quad \varphi \text{ contínua em } L \]  
  
## Referências selecionadas

  * **University of Washington, M. Greenberg**. [Basic Theorems About Limits](https://sites.math.washington.edu//~greenber/MATH327-LimitTheorems.pdf)

  * **University of Wisconsin, J. Robbin**. [Calculus: Lecture Notes](https://people.math.wisc.edu/~angenent/Free-Lecture-Notes/free221.pdf)

  * **University of California Davis, J. K. Hunter**. [Limits of Functions](https://www.math.ucdavis.edu/~hunter/m125a/intro_analysis_ch2.pdf)
