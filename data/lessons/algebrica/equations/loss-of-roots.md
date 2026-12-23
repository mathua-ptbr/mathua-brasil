> Conteúdo adaptado de [Algebrica](https://algebrica.org/loss-of-roots/), CC BY-NC 4.0

## Perda de raízes

A perda de raízes ocorre quando uma manipulação algébrica elimina uma ou mais [raízes](<../roots-of-a-polynomial/>) de uma [equação](<../equations/>), produzindo um resultado que é apenas um conjunto parcial de soluções. A causa mais frequente é dividir ambos os lados da equação por uma expressão que contém a incógnita, uma operação que só é válida quando se garante que essa expressão é diferente de zero. Considere, por exemplo, a equação:

\[x(2x-5) = x\]

Um erro comum é cancelar o fator \(x\) que aparece em ambos os lados:

\[\cancel{x}(2x-5) = \cancel{x}\]

Isso reduz a equação a uma equação do 1º grau em \(x\):

\[2x - 5 = 1\] \[x = \frac{6}{2} = 3\]

O cancelamento equivale a dividir ambos os lados por \(x\), uma operação que pressupõe \(x \neq 0\). O caso \(x = 0\) é descartado silenciosamente, e uma solução é perdida.

De modo mais geral, qualquer fator que contenha a incógnita só pode ser cancelado em ambos os lados depois de verificar que ele não pode ser igual a zero. Quando essa condição não pode ser estabelecida, a equação deve ser fatorada em vez de simplificada por divisão.

## Método correto

A abordagem correta consiste em levar a equação à forma padrão antes de qualquer outra manipulação. Em vez de tentar simplificar fatores, todos os termos são passados para um dos lados, de modo que a equação assuma a forma \(ax^2 + bx + c = 0\). Partindo da equação:

\[x(2x-5) = x\]

Desenvolvendo o lado esquerdo e subtraindo \(x\) de ambos os membros, obtém-se o seguinte.

\begin{align} 2x^2 - 5x - x &= 0 \\\\[6pt] 2x^2 - 6x &= 0 \\\\[6pt] 2x(x - 3) &= 0 \end{align}

O resultado é uma [equação do 2º grau incompleta](<../incomplete-quadratic-equations/>) em que o termo constante \(c\) é zero. Aplicando a propriedade do produto nulo, o produto \(2x(x-3)\) se anula se e somente se pelo menos um dos dois fatores for zero.

Igualando cada fator a zero separadamente, obtêm-se as duas soluções da equação.

\[x_1 = 0 \qquad x_2 = 3\]

##### A solução \(x_1 = 0\), descartada pelo cancelamento incorreto, é recuperada como consequência direta da forma fatorada. A equação admite duas soluções reais distintas, nenhuma das quais coincide com o valor obtido pelo procedimento falho.

## Princípios gerais

Vários princípios ajudam a evitar a perda involuntária de soluções ao resolver equações.

A estratégia mais confiável é passar todos os termos para um dos lados e reduzir a equação a zero, fatorando em seguida a expressão resultante. Uma vez que a equação esteja escrita como um produto de fatores igual a zero, a propriedade do produto nulo garante que toda solução corresponde à anulação de pelo menos um fator, e nenhuma pode ser esquecida.

A divisão de ambos os lados por uma expressão que envolve a incógnita deve ser evitada, a menos que se saiba que essa expressão é diferente de zero em todo o domínio. Quando tal divisão parecer necessária, o caso em que o divisor é igual a zero deve ser analisado separadamente, pois ele próprio pode fornecer uma solução válida.

Quando uma equação envolve radicais de índice par, tanto a raiz quadrada positiva quanto a negativa devem ser mantidas como candidatas. Restringir a atenção à raiz principal sem verificar o outro sinal é uma fonte comum de conjuntos de soluções incompletos.

Por fim, substituir cada solução candidata de volta na equação original continua sendo um passo essencial, em particular depois de elevar ambos os lados ao quadrado ou de realizar qualquer transformação que não seja estritamente reversível. Essa verificação detecta tanto as soluções estranhas introduzidas pela manipulação quanto as soluções válidas que possam ter sido descartadas.

## Perda de raízes ao elevar ao quadrado

Uma segunda fonte comum de perda de raízes surge ao resolver [equações irracionais](<../irrational-equations/>). Elevar ambos os lados de uma equação ao quadrado é uma técnica padrão para eliminar radicais, mas não é uma transformação de equivalência: a equação elevada ao quadrado pode admitir soluções que a original não admite e, inversamente, uma aplicação incorreta do método pode suprimir soluções válidas. Considere a equação:

\[\sqrt{2x + 1} = x - 1\]

Elevando ambos os lados ao quadrado, obtém-se o seguinte:

\begin{align} 2x + 1 &= (x-1)^2 \\\\[6pt] 2x + 1 &= x^2 - 2x + 1 \\\\[6pt] x^2 - 4x &= 0 \\\\[6pt] x(x - 4) &= 0 \end{align}

As duas candidatas são \(x_1 = 0\) e \(x_2 = 4\). Substituindo de volta na equação original, \(x_1 = 0\) fornece \(\sqrt{1} = -1\), o que é falso, logo \(x_1 = 0\) é uma solução estranha introduzida pela elevação ao quadrado. A única solução válida é \(x_2 = 4\).

###### Nesse caso, nenhuma raiz é perdida, mas o exemplo ilustra por que a verificação é indispensável: elevar ao quadrado pode tanto introduzir soluções espúrias quanto, se aplicado de forma seletiva ou incorreta, descartar soluções válidas.

## Perda de raízes em equações racionais

Um erro comum ao resolver [equações racionais](<../rational-equations/>) é multiplicar ambos os lados pelo denominador para eliminar as frações. Se o denominador contém a variável, esse passo só funciona quando o denominador não é zero. Apenas deixar de fora os valores que anulam o denominador não significa que você perde soluções. Mas, se você não verificar se uma solução anula o denominador, poderá incluir respostas que de fato não funcionam.

Por outro lado, se você simplificar a equação cancelando parte do denominador antes de resolver, poderá perder uma solução. Isso acontece porque você remove da sua lista de respostas possíveis qualquer valor que anule a parte cancelada. Por exemplo, considere a equação:

\[\frac{x^2 - 4}{x - 2} = 0\]

Cancelando o fator \((x-2)\) tanto no numerador quanto no denominador, obtém-se \(x + 2 = 0\), logo \(x = -2\). O valor \(x = 2\) é excluído do domínio, pois anula o denominador. Portanto, a equação tem exatamente uma solução, \(x = -2\). Nesse caso, nenhuma raiz é perdida, e o cancelamento é válido porque \(x = 2\) não pertence ao domínio. No entanto, a situação é diferente quando o fator cancelado não corresponde a uma restrição do domínio. Por exemplo, considere:

\[x(x - 3) = 2(x - 3)\]

Cancelando \((x - 3)\) de ambos os lados, obtém-se \(x = 2\). No entanto, \(x = 3\) também satisfaz a equação original, pois ambos os lados são iguais a zero quando \(x = 3\), mas essa solução é perdida com o cancelamento. Assim, a equação tem duas soluções, \(x_1 = 2\) e \(x_2 = 3\), enquanto a simplificação incorreta mantém apenas uma.
