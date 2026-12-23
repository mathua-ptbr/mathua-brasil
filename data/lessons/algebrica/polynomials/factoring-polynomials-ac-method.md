# Fatoração de Polinômios: Método AC


## Introdução

Um trinômio da forma \( ax^2 + bx + c \), em que \( a, b, c \in \mathbb{Z} \) e \( a \neq 0 \), é considerado fatorável sobre \( \mathbb{Z} \) se puder ser escrito como o produto de dois polinômios lineares com coeficientes inteiros. Especificamente, isso ocorre se existirem inteiros \( p, q, r, s \) tais que:

\[ ax^2 + bx + c = (px + q)(rx + s) \]

Expandindo o lado direito, obtém-se \( pr \cdot x^2 + (ps + qr)x + qs \), o que leva às identidades:

\[\begin{align}
a &= pr \\[6pt]
b &= ps + qr \\[6pt]
c &= qs
\end{align}\]

O método AC explora as relações multiplicativas entre essas restrições. Notavelmente:

\[ ac = pr \cdot qs = (ps)(qr) \]

ao mesmo tempo que \( b = ps + qr \). Definindo \( m = ps \) e \( n = qr \), o problema se reduz a encontrar dois inteiros que satisfaçam:

\[\begin{align}
mn &= ac \\[6pt]
m + n &= b
\end{align}\]

A existência de tal par \( (m, n) \) é condição necessária e suficiente para que o trinômio seja fatorável sobre \( \mathbb{Z} \). Se tal par de inteiros não existir, o trinômio é irredutível sobre \( \mathbb{Z} \), embora ainda possa admitir uma fatoração sobre \( \mathbb{Q} \) ou \( \mathbb{R} \), dependendo do sinal do discriminante \( b^2 - 4ac \).

## O método

Considere um trinômio com coeficientes inteiros na forma padrão:
\[ ax^2 + bx + c \]

O procedimento é o seguinte. Calcule o produto \( ac \). Em seguida, identifique os inteiros \( m \) e \( n \), se existirem, tais que \( mn = ac \) e \( m + n = b \). Isso equivale a enumerar os pares de divisores inteiros de \( ac \) e verificar qual par satisfaz a condição de soma. Uma vez encontrados valores adequados, reescreva o termo do meio, dividindo \( bx \) em \( mx + nx \):

\[ ax^2 + bx + c = ax^2 + mx + nx + c \]

Agrupe os termos em pares e coloque em evidência o máximo divisor comum de cada grupo:

\[ ax^2 + mx + nx + c = (ax^2 + mx) + (nx + c) \]

Cada grupo produz um fator monomial, e as duas expressões resultantes compartilham um binômio linear comum. Colocando esse fator comum em evidência, obtém-se a fatoração completa do trinômio como produto de dois polinômios lineares.

As duas ordenações possíveis do par, \( (m, n) \) e \( (n, m) \), resultam em agrupamentos intermediários diferentes, mas necessariamente produzem a mesma fatoração, pois o produto \( (px + q)(rx + s) \) é invariante sob a troca de seus fatores.


Em resumo, o procedimento se reduz aos seguintes passos:

- Calcule \( ac \).
- Liste os pares de divisores inteiros de \( ac \).
- Identifique o par \( (m, n) \) cuja soma é igual a \( b \).
- Reescreva o termo do meio como \( mx + nx \).
- Fatore por agrupamento para extrair o binômio linear comum.
## Exemplo 1

Considere o trinômio \( 2x^2 + 7x + 3 \). Nesse caso, \( a = 2 \), \( b = 7 \) e \( c = 3 \), logo \( ac = 6 \). A tarefa é encontrar inteiros \( m \) e \( n \) tais que \( mn = 6 \) e \( m + n = 7 \). Os pares de inteiros \( (m, n) \) com \( mn = 6 \), listados em valor absoluto, são:

\[ \begin{array}{rrrr} m & n & mn & m+n \\ \hline 1 & 6 & 6 & 7 \\ 2 & 3 & 6 & 5 \\ -1 & -6 & 6 & -7 \\ -2 & -3 & 6 & -5 \end{array} \]

O par \( (m, n) = (1, 6) \) satisfaz ambas as condições. O trinômio pode, portanto, ser reescrito como

\[ 2x^2 + 7x + 3 = 2x^2 + x + 6x + 3 \]

Agrupe os dois primeiros termos e os dois últimos termos da seguinte forma:

\[ 2x^2 + x + 6x + 3 = x(2x + 1) + 3(2x + 1) \]

O binômio \( (2x + 1) \) é um fator comum em ambos os grupos, assim obtemos:

\[ x(2x + 1) + 3(2x + 1) = (x + 3)(2x + 1) \]

Portanto, o trinômio se fatora como:

\[ 2x^2 + 7x + 3 = (x + 3)(2x + 1) \]

Consequentemente, as raízes da equação associada \( 2x^2 + 7x + 3 = 0 \) decorrem da propriedade do produto nulo, que afirma que um produto de números reais é zero se e somente se pelo menos um dos fatores for zero.

Isso resulta em:

\[x_1 = -3 \quad x_2 = -\frac{1}{2}\]

> Esses resultados podem ser verificados usando a fórmula de Bhaskara, que retorna os mesmos valores, confirmando que a fatoração \( (x + 3)(2x + 1) \) está correta.

## Relação com as relações de Girard

As condições \( mn = ac \) e \( m + n = b \), que são centrais no método AC, estão intimamente relacionadas a um resultado clássico da teoria dos polinômios. As relações de Girard afirmam que, para uma equação quadrática mônica \( x^2 + px + q \) com raízes \( x_1 \) e \( x_2 \), valem as seguintes relações:

\[\begin{align}
x_1 + x_2 &= -p \\
x_1 \cdot x_2 &= q
\end{align}\]

No caso especial em que \( a = 1 \), o trinômio se simplifica para \( x^2 + bx + c \), e as condições do método AC tornam-se \( mn = c \) e \( m + n = b \). As relações de Girard para esse polinômio dão \( x_1 + x_2 = -b \) e \( x_1 x_2 = c \), de modo que se tem \( m = -x_1 \) e \( n = -x_2 \): os inteiros procurados pelo método AC são os opostos das raízes, e a busca pelo par equivale a uma aplicação direta das relações de Girard.


Quando \( a \neq 1 \), a correspondência é menos direta, mas ainda está presente. Multiplicando o trinômio por \( a \), obtém-se

\[ a(ax^2 + bx + c) = (ax)^2 + b(ax) + ac \]

que é uma equação quadrática mônica na variável auxiliar \( u = ax \). Aplicar as relações de Girard a esse polinômio reescalado exige identificar dois números cuja soma é \( b \) e cujo produto é \( ac \), o que se alinha precisamente com as condições impostas a \( m \) e \( n \) pelo método AC.

> O método AC pode, portanto, ser interpretado como uma aplicação das relações de Girard a um polinômio reescalado, com a divisão do termo do meio servindo como o mecanismo que transfere a fatoração do polinômio auxiliar de volta ao trinômio original.

## Sobre a irredutibilidade de trinômios quadráticos

Quando nenhum par de inteiros \( (m, n) \) satisfaz \( mn = ac \) e \( m + n = b \), o trinômio é irredutível sobre \( \mathbb{Z} \). Isso ocorre precisamente quando o discriminante \( \Delta = b^2 - 4ac \) não é um quadrado perfeito inteiro.

Quando \( \Delta > 0 \) mas não é um quadrado perfeito inteiro, o trinômio tem duas raízes reais irracionais distintas e é irredutível tanto sobre \( \mathbb{Z} \) quanto sobre \( \mathbb{Q} \); quando \( \Delta < 0 \), ele tem duas raízes complexas conjugadas e é igualmente irredutível sobre \( \mathbb{R} \).

Quando \( \Delta = 0 \), o trinômio tem uma raiz dupla \( x = -b/(2a) \), que é racional mas não necessariamente inteira, de modo que a irredutibilidade sobre \( \mathbb{Z} \) depende de se \( 2a \mid b \). O método AC, sendo de natureza combinatória, termina sem resultado assim que todos os pares de divisores inteiros de \( ac \) forem verificados sem sucesso, e essa exaustão de casos constitui uma prova construtiva da irredutibilidade sobre \( \mathbb{Z} \).


Para ilustrar, considere o trinômio \( 3x^2 + 5x + 4 \). Nesse caso, \( a = 3 \), \( b = 5 \) e \( c = 4 \), resultando em \( ac = 12 \). Os pares de divisores inteiros de 12 são os seguintes:

\[ \begin{array}{rrrr} m & n & mn & m+n \\ \hline 1 & 12 & 12 & 13 \\ 2 & 6 & 12 & 8 \\ 3 & 4 & 12 & 7 \\ -1 & -12 & 12 & -13 \\ -2 & -6 & 12 & -8 \\ -3 & -4 & 12 & -7 \end{array} \]

Nenhum desses pares satisfaz a condição \( m + n = 5 \). O discriminante confirma isso: \( \Delta = b^2 - 4ac = 25 - 48 = -23 < 0 \). Como \( \Delta < 0 \), o trinômio tem duas raízes complexas conjugadas:

\[\begin{align}
x_{1,2} &= \frac{-5 \pm i\sqrt{23}}{6}
\end{align}\]

Assim, o trinômio não admite fatoração sobre \( \mathbb{R} \), nem sobre \( \mathbb{Z} \).

## Limitações do método AC

O método AC é eficaz quando os coeficientes são inteiros pequenos e a busca por divisores termina rapidamente. Seu custo computacional cresce com o número de pares de divisores inteiros de \( ac \).

Quando \( |ac| \) é grande, a enumeração se torna trabalhosa e o método perde sua vantagem prática em relação à aplicação direta da fórmula de Bhaskara. Mais fundamentalmente, o método está intrinsecamente ligado à fatoração sobre \( \mathbb{Z} \).

Quando o trinômio é irredutível sobre \( \mathbb{Z} \) mas possui raízes reais, é preciso recorrer à fórmula de Bhaskara, que retorna as raízes exatas independentemente de o discriminante ser um quadrado perfeito.

## Uma conexão adicional

Multiplicar o trinômio \( ax^2 + bx + c \) por \( a \) produz uma equação quadrática mônica na variável auxiliar \( u = ax \):

\[\begin{align}
a(ax^2 + bx + c) &= (ax)^2 + b(ax) + ac \\[6pt]
&= u^2 + bu + ac
\end{align}\]

Esse polinômio se fatora sobre \( \mathbb{Z} \) como \( (u + m)(u + n) \), em que \( mn = ac \) e \( m + n = b \).

Substituindo de volta \( u = ax \), obtém-se \( (ax + m)(ax + n) = a^2x^2 + b(ax) + ac \), que é igual a \( a(ax^2 + bx + c) \), confirmando a identidade sem sair de \( \mathbb{Z}[x] \).

Esse argumento de reescalonamento demonstra que o método AC é equivalente a fatorar uma equação quadrática mônica em uma variável reescalada, e se conecta à noção de redutibilidade no anel de polinômios \( \mathbb{Z}[x] \). O trinômio \( ax^2 + bx + c \) é redutível em \( \mathbb{Z}[x] \) se e somente se o par de inteiros \( (m, n) \) existir.
