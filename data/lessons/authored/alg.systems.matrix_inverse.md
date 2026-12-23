# Resolvendo sistemas com matrizes inversas

Um sistema linear pode ser escrito como \(A\mathbf{x} = \mathbf{b}\). Quando a matriz de coeficientes \(A\) é invertível, multiplicar ambos os lados por \(A^{-1}\) dá \(\mathbf{x} = A^{-1}\mathbf{b}\). O método da inversa resolve o sistema em um único produto de matrizes.

## O determinante

Para uma matriz \(2 \times 2\) com entradas \(a, b, c, d\), o determinante é \(ad - bc\). A matriz tem inversa somente quando o determinante é diferente de zero.

O determinante também mede como a matriz escala a área. Um determinante nulo colapsa o plano sobre uma reta ou um ponto, e esse colapso é a razão pela qual o sistema perde uma solução única.

Para \(A = \begin{pmatrix}2 & 1\\ 3 & 4\end{pmatrix}\), o determinante é \(2 \times 4 - 1 \times 3 = 5\). A matriz é invertível, então o sistema tem uma solução.

## A coordenada x

A inversa de uma matriz \(2 \times 2\) é \(\frac{1}{ad-bc}\begin{pmatrix}d & -b\\ -c & a\end{pmatrix}\). Aplicando-a a \(\mathbf{b} = (e, f)\), obtemos \(x = (de - bf)/(ad-bc)\).

O numerador é um determinante por si só. Substituir a primeira coluna de \(A\) por \(\mathbf{b}\) e calcular o determinante produz \(de - bf\), que é a regra de Cramer disfarçada.

Para o sistema \(2x + y = 8\) e \(3x + 4y = 20\), o determinante é 5 e \(x = (4 \times 8 - 1 \times 20)/5 = 12/5\). O método da inversa e a substituição concordam.

## A coordenada y

A segunda coordenada é \(y = (af - ce)/(ad-bc)\). É o determinante com a segunda coluna substituída por \(\mathbf{b}\), dividido pelo determinante de \(A\).

As duas coordenadas são obtidas da mesma matriz inversa. Uma vez conhecidos o determinante e as quatro entradas da inversa, cada coordenada é um numerador e uma divisão.

Para o mesmo sistema, \(y = (2 \times 20 - 3 \times 8)/5 = 16/5\). Substituir ambos os valores em qualquer uma das equações originais confirma o par.

O método da inversa é mais útil quando vários sistemas compartilham a mesma matriz de coeficientes. A inversa é calculada uma vez, e cada novo lado direito custa apenas um produto de matrizes.
