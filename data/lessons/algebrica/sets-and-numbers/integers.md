# Números inteiros


## Definição

Entre os diferentes tipos de números, os inteiros surgem quando estendemos os números naturais para incluir os opostos aditivos de toda quantidade positiva. Nesse sistema ampliado encontramos todas as quantidades inteiras, tanto positivas quanto negativas, juntamente com o zero. O conjunto é denotado por \(\mathbb{Z}\). Simbolicamente escrevemos:
\[
\mathbb{Z} = \{\ldots,-3,-2,-1,0,1,2,3,\ldots\}
\]

![Os inteiros estendem os números naturais ao incluir seus opostos negativos, formando um conjunto simétrico em torno do zero.](/diagrams/algebrica/integers-1.svg)

uma coleção infinita de pontos igualmente espaçados ao longo da reta numérica.
![A distância entre quaisquer dois inteiros consecutivos é sempre 1, e não há outros inteiros entre eles.](/diagrams/algebrica/integers-2.svg)


Uma construção rigorosa modela cada inteiro como uma classe de pares ordenados de números naturais. Tomemos pares \((a,b)\) com \(a,b \in \mathbb{N}\) e digamos que dois pares pertencem à mesma classe sempre que:
\[
(a,b) \sim (c,d) \quad \longleftrightarrow \quad a + d = b + c
\]

O par \((a,b)\) representa a diferença líquida entre \(a\) e \(b\):  
- Pares com componentes iguais formam a classe correspondente a 0.
- Pares em que o primeiro componente predomina formam os inteiros positivos.  
- Pares em que o segundo predomina formam os negativos.

Por exemplo, considere o par de números naturais \((2,5).\) Na construção que edifica os inteiros a partir de pares ordenados, esse elemento representa a quantidade líquida obtida ao comparar seus dois componentes. Como a segunda entrada é maior que a primeira, o par corresponde a um inteiro negativo:
\[
2 - 5 = -3
\]

Essa interpretação se justifica pelo fato de que dois pares representam o mesmo inteiro exatamente quando pertencem à mesma classe de equivalência, o que ocorre sempre que:
\[
(a,b) \sim (c,d) \quad \longleftrightarrow \quad a + d = b + c
\]

Por exemplo, o par \((4,7)\) pertence à mesma classe que \((2,5)\), pois:
\[
4 + 5 = 9 \qquad \text{e} \qquad 7 + 2 = 9
\]

Embora os componentes sejam diferentes, ambos os pares codificam a mesma diferença global, o inteiro \(-3.\)

## Os inteiros como anel algébrico

Quando dizemos que os inteiros formam um anel, queremos dizer que o conjunto \(\mathbb{Z}\) vem equipado com duas operações, adição e multiplicação, que interagem de maneira estruturada e previsível. Essa estrutura garante que a aritmética com inteiros se comporte de forma consistente, independentemente de quão grandes ou pequenos sejam os números envolvidos.

Os axiomas de anel para \((\mathbb{Z}, +, \cdot)\) são os seguintes. Para todos \(a, b, c \in \mathbb{Z}\):

+ Fechamento: a soma e o produto de quaisquer dois inteiros são novamente inteiros: \(a + b \in \mathbb{Z}\) e \(ab \in \mathbb{Z}.\)
+ Associatividade: ambas as operações são associativas: \(a + (b+c) = (a+b) + c\) e \(a(bc) = (ab)c.\)
+ Elementos neutros: existem elementos neutros para ambas as operações: \(a + 0 = a\) e \(a \cdot 1 = a.\)
+ Inversos aditivos: todo inteiro tem um oposto: \(a + (-a) = 0.\)
+ Comutatividade da adição: a ordem das parcelas não afeta o resultado: \(a + b = b + a.\)
+ Distributividade: a multiplicação distribui sobre a adição: \(a(b+c) = ab + ac.\)

A multiplicação em \(\mathbb{Z}\) também é comutativa, isto é, \(ab = ba\) para todos \(a, b \in \mathbb{Z}\), o que faz de \((\mathbb{Z}, +, \cdot)\) um anel comutativo. Observe que os inteiros não possuem inversos multiplicativos em geral: os únicos inteiros \(a\) para os quais \(a^{-1} \in \mathbb{Z}\) são \(a = 1\) e \(a = -1\), razão pela qual \(\mathbb{Z}\) é um anel, mas não um corpo.

> Um corpo estende a estrutura de anel ao exigir que todo elemento não nulo também tenha um inverso multiplicativo. Os números racionais \(\mathbb{Q}\) e os números reais \(\mathbb{R}\) são exemplos padrão; os inteiros não o são, pois \(2^{-1} \notin \mathbb{Z}\).

## Propriedades fundamentais dos inteiros

Compatibilidade com a igualdade: sempre que dois inteiros satisfazem \(a = b\), qualquer operação aplicada a ambos os lados preserva essa igualdade. Em particular:
\[a + c = b + c \]
\[ac = bc\]


Leis comutativas: a ordem dos operandos não afeta o resultado:
\[a\ + b = b + a \]
\[ab = ba\]


Leis associativas: agrupar os termos não altera o resultado:
\[a + (b + c) = (a + b) + c \]
\[a(bc) = (ab)c \]


Lei distributiva: a multiplicação distribui sobre a adição:
   \[
   a(b + c) = ab + ac
   \]


Os inteiros também incluem elementos neutros para as duas operações: somar zero deixa qualquer inteiro inalterado, e multiplicar por um preserva seu valor:
\[
a + 0 = a \qquad a \cdot 1 = a
\]

## Inteiros na base 10

Os inteiros costumam ser escritos usando o sistema decimal, isto é, a base 10. Cada dígito em um número carrega um peso posicional determinado por uma potência de dez correspondente. Combinando esses dígitos ponderados, podemos reconstruir o valor completo do inteiro. Considere, por exemplo, o número 235. Usando o princípio posicional, podemos expressar o número como uma soma de potências de dez:
\[
235 = 2 \times 10^{2} + 3 \times 10^{1} + 5 \times 10^{0}
\]

Essa decomposição mostra exatamente como cada dígito contribui para o valor final. A tabela a seguir resume a estrutura do número:

| Dígito | Valor posicional | Contribuição |
|-------|-------------|--------------|
| 2     | \(10^{2}\) (centenas) | \(2 \times 10^{2} = 200\) |
| 3     | \(10^{1}\) (dezenas)     | \(3 \times 10^{1} = 30\)  |
| 5     | \(10^{0}\) (unidades)    | \(5 \times 10^{0} = 5\)   |

Somando essas contribuições, recuperamos o inteiro:
\[
235 = 200 + 30 + 5
\]

> O mesmo mecanismo se aplica a qualquer inteiro escrito em notação decimal. Cada dígito atua como um coeficiente que multiplica uma potência de dez específica, e o próprio inteiro é obtido somando todas essas contribuições posicionais.

## O sistema binário

Embora os inteiros sejam comumente escritos na base 10, outros sistemas de numeração são igualmente válidos e, às vezes, mais convenientes. Uma alternativa especialmente importante é a base 2, ou sistema binário, que usa apenas os dígitos 0 e 1. Essa representação é fundamental na ciência da computação e na eletrônica digital, em que a informação é armazenada e processada por meio de dispositivos de dois estados. Na base 2, cada posição corresponde a uma potência de dois, e não a uma potência de dez. Qualquer inteiro pode ser reescrito em binário expandindo-o como uma soma de potências de dois ponderadas. Por exemplo, considere o inteiro:
\[
53
\]
Para convertê-lo em binário, dividimos repetidamente por 2 e registramos os restos. Lendo os restos de baixo para cima, obtemos a expansão binária.

| Divisão por 2 | Quociente | Resto |
|--------------:|:--------:|:---------:|
| \(53 \div 2\) | 26       | 1         |
| \(26 \div 2\) | 13       | 0         |
| \(13 \div 2\) | 6        | 1         |
| \(6 \div 2\)  | 3        | 0         |
| \(3 \div 2\)  | 1        | 1         |
| \(1 \div 2\)  | 0        | 1         |

Lendo os restos de baixo para cima, obtemos a representação binária \(53 = 110101.\) Podemos verificar a conversão expandindo os dígitos binários em potências de dois:

| Dígito binário | Potência de dois      | Contribuição              |
|--------------|-------------------|---------------------------|
| 1            | \(2^{5}\)         | \(1 \times 2^{5} = 32\)   |
| 1            | \(2^{4}\)         | \(1 \times 2^{4} = 16\)   |
| 0            | \(2^{3}\)         | \(0 \times 2^{3} = 0\)    |
| 1            | \(2^{2}\)         | \(1 \times 2^{2} = 4\)    |
| 0            | \(2^{1}\)         | \(0 \times 2^{1} = 0\)    |
| 1            | \(2^{0}\)         | \(1 \times 2^{0} = 1\)    |


A soma das contribuições confirma a conversão:
\[
32 + 16 + 0 + 4 + 0 + 1 = 53
\]

## O operador módulo

A aritmética modular descreve como os inteiros se comportam quando estamos interessados apenas em seus restos após a divisão por um inteiro fixo \(n\). Dentro de \(\mathbb{Z}\), dois inteiros são ditos equivalentes módulo \(n\) quando diferem por um múltiplo de \(n\). Por exemplo, na aritmética módulo 12, os inteiros 14 e 2 representam a mesma classe residual porque \(14 - 2 = 12\). A adição e a multiplicação são realizadas como de costume, mas o resultado final é substituído por seu resto na divisão por \(n\). Por exemplo:

\[7 + 9 \equiv 4 \pmod{12}\]
\[ 5 \times 7 \equiv 11 \pmod{12}\]

> No caso de \(5 \times 7\), o produto é \(35 = 24 + 11\); como 24 é múltiplo de 12, o valor do produto módulo 12 é o resto 11.


Esse tipo de aritmética é amplamente utilizado além da matemática pura. Na ciência da computação, o operador módulo é essencial para extrair restos, gerar padrões cíclicos e manter valores dentro de um intervalo limitado. Um exemplo familiar envolve os meses do ano: somar \(n\) meses é naturalmente tratado módulo 12, pois a contagem de meses dá a volta após dezembro.

Em muitas linguagens de programação, incluindo Java, o operador módulo é escrito como `%`. O exemplo a seguir calcula o mês que ocorre três meses após outubro:

````
int month = 10; // October
int result = (month + 3) % 12;  
System.out.println(result);  // Output: 1  (January)
// Using modulo 12, the expression (month + 3) does not yield 13.
// Instead, 13 is reduced to its remainder when divided by 12, which is 1.
````

## Os inteiros e o papel da indução

Em matemática, várias propriedades estruturais dos inteiros dependem da natureza recursiva dos números naturais. Os naturais formam a base a partir da qual os inteiros são construídos, e muitas afirmações sobre \( \mathbb{Z} \) podem ser remontadas a propriedades estabelecidas primeiramente em \( \mathbb{N} \). O mecanismo que permite essas construções e demonstrações passo a passo é o Princípio da Indução Matemática.

Partindo da definição formal de conjunto indutivo, consideremos um conjunto \( A \subseteq \mathbb{N} \) definido por uma propriedade \( p(n) \), tal que \(A = \lbrace n \in \mathbb{N} \mid p(n) \rbrace\). Suponha que as seguintes condições valham:

+ \( p(0) \) é verdadeira, isto é, \( 0 \in A. \)
+ \( p(n) \rightarrow p(n+1) \\,\forall \\ n \in \mathbb{N}.\) Se \( n \in A \), então \( n+1 \in A.\)

Assim, \( p(n) \) é verdadeira para todo \( n \in \mathbb{N}.\) Uma ilustração concreta mostra como isso se estende aos inteiros. Considere a afirmação de que a soma dos primeiros \( n \) inteiros positivos é igual a:

\[ \frac{n(n+1)}{2} \]

O caso base \( n = 1 \) é imediato: ambos os lados valem 1. Para o passo indutivo, supondo que a identidade valha para algum \( n \), soma-se \( n+1 \) a ambos os lados e verifica-se que o resultado coincide com a fórmula calculada em \( n+1 \). Como os números naturais se imergem em \( \mathbb{Z} \) como os inteiros não negativos, essa identidade também vale em \(\mathbb{Z}\), e o mesmo método se estende a qualquer afirmação sobre \(\mathbb{Z}\) que possa ser reduzida a uma propriedade de \(\mathbb{N}\) por meio da construção dos inteiros a partir de pares ordenados de naturais.
