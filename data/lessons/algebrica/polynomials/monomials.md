# Monômios


## Definição

Um monômio é uma expressão algébrica formada por um único termo. Ele é escrito como o produto de um coeficiente numérico e uma ou mais variáveis, cada uma elevada a um expoente inteiro não negativo. A forma geral de um monômio é:

\[
a \cdot x_1^{n_1} \cdot x_2^{n_2} \cdot \dots \cdot x_k^{n_k}
\]

- \(a \in \mathbb{R}\) é o coeficiente numérico.
- \(x_1, x_2, \dots, x_k\) são as variáveis.
- \(n_1, n_2, \dots, n_k \in \mathbb{N}_0\) são os expoentes.

O monômio nulo é o caso especial em que \(a = 0\). Ele é considerado um monômio, mas seu grau é deixado indefinido.


Exemplos de monômios incluem:

- 4: uma constante real não nula (apenas coeficiente, sem variáveis).
- \( -2x \): coeficiente \(-2\) e variável \(x\) com expoente 1.
- \( 3x^2y \): coeficiente 3, variável \(x\) com expoente 2, variável \(y\) com expoente 1.
- 0: o monômio nulo.

Um monômio em \(k\) variáveis pode ser visto como um elemento do anel de polinômios \(\mathbb{R}[x_1, \dots, x_k]\), no qual ele corresponde a um único termo da forma \(a \cdot x_1^{n_1} \cdots x_k^{n_k}\).

> Um anel é uma estrutura algébrica com duas operações, adição e multiplicação, que satisfazem associatividade, distributividade e a existência de um elemento neutro aditivo e de inversos aditivos.


Um polinômio é chamado de homogêneo se todos os seus termos têm o mesmo grau total. Como um monômio é formado por um único termo, todo monômio é homogêneo por definição. Os monômios de grau \(d\) em \(k\) variáveis formam uma base para o espaço vetorial sobre \(\mathbb{R}\) dos polinômios homogêneos de grau \(d\). Por exemplo, \(x^2, xy, y^2\) formam uma base para o espaço dos polinômios homogêneos de grau 2 em duas variáveis.

## Por que os expoentes de um monômio devem ser inteiros não negativos

A restrição de que os expoentes sejam inteiros não negativos decorre diretamente da definição de polinômio: cada variável deve aparecer com um expoente em \(\mathbb{N}\_0\). Isso garante que um monômio represente um produto finito de variáveis, sem divisões ou radicais envolvidos. As expressões a seguir não são monômios:

\[
3x^{-1} \qquad 5x^{1/2} \qquad \frac{4}{x}
\]

No primeiro caso, \(x^{-1} = 1/x\), um expoente negativo introduz uma divisão.
No segundo, \(x^{1/2} = \sqrt{x}\), um expoente fracionário introduz um radical.
O terceiro caso, \(4/x = 4x^{-1}\), é simplesmente um expoente negativo disfarçado.

## Grau de um monômio

O grau de um monômio é a soma dos expoentes de todas as suas variáveis. Para o monômio \( ab^2c^3 \), os expoentes são 1, 2 e 3, então seu grau é:

\[1 + 2 + 3 = 6\]

O grau de uma constante não nula é 0, pois não há variáveis presentes. O monômio nulo não tem grau definido.


O grau parcial de um monômio em relação a uma dada variável é o expoente dessa variável. Para o monômio \(3x^2y^3\), o grau parcial em \(x\) é 2 e o grau parcial em \(y\) é 3. O grau total é a soma de todos os graus parciais:

\[2 + 3 = 5\]


O número total de monômios de grau \(d\) em \(k\) variáveis pode ser determinado usando o seguinte coeficiente binomial:

\[\binom{d+k-1}{k-1}\]

Por exemplo, os monômios de grau 2 em 2 variáveis são \(x^2\), \(xy\) e \(y^2\). Isso corresponde a: \[\binom{2+2-1}{2-1} = \binom{3}{1} = 3\]

## Monômios semelhantes, opostos e iguais

Dois monômios são definidos como semelhantes se possuem partes literais idênticas, ou seja, as mesmas variáveis elevadas aos mesmos expoentes. Por exemplo, \( 3x^2y \) e \( -5x^2y \) são monômios semelhantes.

Dois monômios são considerados opostos se são semelhantes e seus coeficientes somam zero. Por exemplo, \( 4xy \) e \( -4xy \) são monômios opostos.

Dois monômios são definidos como iguais se têm tanto a mesma parte literal quanto o mesmo coeficiente. Formalmente, dois monômios são iguais se, e somente se, são semelhantes e seus coeficientes são iguais.

## Adição e subtração de monômios

Na álgebra de polinômios, a adição ou subtração de monômios é regida por regras específicas. Os monômios podem ser combinados apenas se suas variáveis e os expoentes correspondentes forem idênticos. Nesses casos, os coeficientes são somados ou subtraídos, enquanto as variáveis e os expoentes permanecem inalterados. Por exemplo:

\[3x + 2x = 5x\]

Para a expressão \(3x^2 + 2x\), os monômios não podem ser combinados porque têm partes literais diferentes.

## Produto de monômios

Os monômios podem ser multiplicados multiplicando seus coeficientes e somando os expoentes das variáveis semelhantes. Por exemplo, o produto de \( (3x^2)(2x^3) \) pode ser calculado da seguinte forma:

- Primeiro, multiplicamos os coeficientes: \( 3 \times 2 = 6 \)
- Em seguida, somamos os expoentes das variáveis semelhantes: \( 2+3 = 5 \)

Assim, obtemos:

\[(3x^2)(2x^3) = 6x^{2+3} = 6x^5 \]

A mesma regra se aplica a monômios com múltiplas variáveis: multiplique os coeficientes e some os expoentes de cada variável independentemente. Por exemplo:

\[(3x^2y)(2xy^3) = 6x^{2+1}y^{1+3} = 6x^3y^4 \]


O produto de monômios é tanto comutativo quanto associativo, pois a multiplicação em \(\mathbb{R}[x_1, \dots, x_k]\) herda essas propriedades de \(\mathbb{R}\). Isso significa que a ordem e o agrupamento dos fatores não afetam o resultado:

\[(3x^2y)(2xy^3) = (2xy^3)(3x^2y) = 6x^3y^4\]


O conjunto de todos os monômios em \(k\) variáveis com coeficientes em \(\mathbb{R}\) é fechado sob multiplicação, pois o produto de quaisquer dois monômios resulta em outro monômio. Consequentemente, os monômios constituem um semigrupo multiplicativo dentro do anel de polinômios \(\mathbb{R}[x\_1, \dots, x\_k].\)

## Divisão de monômios

Para dividir monômios, divida seus coeficientes e subtraia os expoentes das variáveis semelhantes. Por exemplo:

\[ \frac{6x^5}{2x^2} = 3x^{5-2} = 3x^3 \]

Essa regra também se aplica a monômios com múltiplas variáveis: divida os coeficientes e subtraia os expoentes de cada variável independentemente. Por exemplo:

\[ \frac{6x^3y^2}{2xy} = 3x^{3-1}y^{2-1} = 3x^2y \]

Se o expoente no divisor for maior que o do dividendo, o resultado terá um expoente negativo, que pode ser reescrito como uma fração. Por exemplo:

\[ \frac{x^2}{3x^3} = \frac{1}{3} x^{2-3} = \frac{1}{3} x^{-1} = \frac{1}{3x} \]

Dividir monômios é simples quando as bases são iguais. Em contrapartida, dividir polinômios é mais complexo e exige métodos estruturados, como a divisão longa ou o método de Briot-Ruffini.

## Potências

Quando um monômio é elevado a uma potência, o expoente se aplica a cada fator: o coeficiente é elevado a essa potência, e os expoentes das variáveis são multiplicados por ela. Para um monômio elevado a uma potência inteira positiva \(n\):

\[(a \cdot x_1^{n_1} \cdots x_k^{n_k})^n = a^n \cdot x_1^{n_1 \cdot n} \cdots x_k^{n_k \cdot n}\]

Por exemplo:

\[(3x^3)^2 = 3^2 \cdot x^{3 \cdot 2} = 9x^6\]

A mesma regra se estende a monômios com múltiplas variáveis:

\[(2x^2y^3)^3 = 2^3 \cdot x^{2 \cdot 3} \cdot y^{3 \cdot 3} = 8x^6y^9\]

Quando \(n = 0\), qualquer monômio não nulo elevado à potência zero é igual a 1, pois \(a^0 = 1\) e \(x_i^{0} = 1\) para todo \(i\).

## MDC e MMC de monômios

O máximo divisor comum (MDC) de dois ou mais monômios é definido como o monômio com o maior coeficiente que divide todos os coeficientes dados e o menor expoente para cada variável presente em todos os monômios. Em contrapartida, o mínimo múltiplo comum (MMC) é o monômio com o menor coeficiente divisível por todos os coeficientes dados e o maior expoente para cada variável presente em qualquer um dos monômios.

Por exemplo, considere os monômios \(12x^3y^2\) e \(8x^2y^4\). O MDC dos coeficientes é \(\gcd(12, 8) = 4\). Para cada variável, seleciona-se o menor expoente: \(\min(3,2) = 2\) para \(x\) e \(\min(2,4) = 2\) para \(y\). Portanto, o MDC é:

\[\gcd(12x^3y^2,\\, 8x^2y^4) = 4x^2y^2\]

Para o MMC, o mínimo múltiplo comum dos coeficientes é \(\text{lcm}(12, 8) = 24\). Para cada variável, seleciona-se o maior expoente: \(\max(3,2) = 3\) para \(x\) e \(\max(2,4) = 4\) para \(y\). Portanto, o MMC é:

\[\text{lcm}(12x^3y^2,\\, 8x^2y^4) = 24x^3y^4\]

Uma variável que aparece em apenas um dos monômios é incluída no MMC com seu expoente completo, mas é excluída do MDC.
