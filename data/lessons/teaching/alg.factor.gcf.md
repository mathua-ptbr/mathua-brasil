> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Fatoração em Evidência do Fator Comum

No Capítulo , aprendemos a multiplicar polinômios, como quando você começa com $(x+2)(x+3)$ e obtém $x^2+5x+6$. Este capítulo, começando por esta seção, trata do processo *oposto*---a fatoração. Por exemplo, começar com $x^2+5x+6$ e obter $(x+2)(x+3)$. Começaremos com o tipo mais simples de fatoração: por exemplo, começar com $x^2+2x$ e obter $x(x+2)$.

## Motivação para a Fatoração

Quando você escreve $x^2+2x$, você tem uma expressão algébrica formada por dois termos---duas partes que são *somadas*. Quando você escreve $x(x+2)$, você tem uma expressão algébrica formada por dois fatores---duas partes que são *multiplicadas*. A fatoração é útil porque, às vezes (mas nem sempre), ter sua expressão escrita como partes que são *multiplicadas* torna mais fácil simplificar a expressão.

Você já viu isso com frações. Para simplificar $\frac{15}{35}$, decompor o numerador e o denominador em fatores é útil: $\frac{3\cdot5}{7\cdot5}$. Agora você pode ver que os fatores 5 se cancelam.

Há outras razões para valorizar a fatoração. Uma delas é que existe uma relação entre um polinômio fatorado e os interceptos horizontais de seu gráfico. Por exemplo, no gráfico de $y=(x+2)(x-3)$, os interceptos horizontais são $(-2,0)$ e $(3,0)$. Observe que os valores de $x$ são $-2$ e 3, e pense no que acontece quando você substitui esses números no lugar de $x$ em $y=(x+2)(x-3)$. Exploraremos isso mais detalhadamente na Seção .
## Identificando o Máximo Divisor Comum

A técnica mais básica de fatoração envolve reconhecer o *máximo divisor comum* entre duas expressões, que é o maior fator que divide ambas as expressões de forma exata. Por exemplo, o máximo divisor comum entre 6 e 8 é 2, pois 2 divide exatamente tanto 6 quanto 8, e nenhum número maior dividiria exatamente tanto 6 quanto 8.

De forma semelhante, o máximo divisor comum entre $4x$ e $3x^2$ é $x$. Se você escrever $4x$ como um produto de seus fatores, você tem $2\cdot 2 \cdot x$. E se você fatorar completamente $3x^2$, você tem $3\cdot x\cdot x$. O único fator que eles têm em comum é $x$, então esse é o máximo divisor comum. Nenhuma expressão maior divide exatamente ambas as expressões.

**Exemplo**

Encontrando o Máximo Divisor Comum

Qual é o fator comum entre $6x^2$ e $70x$? Decomponha cada um deles em seus fatores:

$$
\begin{aligned}6x^2 & =2\cdot3\cdot x\cdot x & 70x & =2\cdot5\cdot7\cdot x \\ 6x^2 & =\attention{2}\cdot3\cdot \attention{x}\cdot x & 70x & =\attention{2}\cdot5\cdot7\cdot \attention{x}\end{aligned}
$$

Com 2 e $x$ em comum, o máximo divisor comum é $2x$.

**Exercício**

## Fatorando em Evidência o Máximo Divisor Comum

Aprendemos a propriedade distributiva: $a(b+c)=ab+ac$. Talvez você tenha pensado nisso como uma forma de "distribuir" o número $a$ para cada um de $b$ e $c$. Nesta seção, usaremos a propriedade distributiva no sentido oposto. Se você tem uma expressão $ab+ac$, ela é igual a $a(b+c)$. Nesse exemplo, colocamos $a$ em evidência, que é o fator comum entre $ab$ e $ac$.

Os passos a seguir usam a propriedade distributiva para colocar em evidência o máximo divisor comum entre dois ou mais termos.

Fatorando em Evidência o Máximo Divisor Comum

1. Identifique o máximo divisor comum em todos os termos.
2. Escreva o máximo divisor comum fora de um par de parênteses com os sinais de adição ou subtração apropriados dentro.
3. Para cada termo da expressão original, por quanto você multiplicaria o máximo divisor comum para resultar naquele termo? Escreva sua resposta dentro dos parênteses.

**Exemplo**

Para fatorar $12x^2+15x$:

1. O máximo divisor comum entre $12x^2$ e $15x$ é $3x$.
2. $3x(\phantom{4x}+\phantom{5})$
3. $3x(4x+5)$

**Exemplo**

Fatore o polinômio $3x^3+3x^2-9$.

1. Identificamos o máximo divisor comum como 3, pois 3 é o único fator comum entre $3x^3$, $3x^2$ e 9.
2. Escrevemos:
   $$
    3x^3+3x^2-9=3(\phantom{x^2}+\phantom{x^2}-\phantom{3}) 
   $$
   .
3. Fazemos a pergunta "3 vezes o quê dá $3x^3$?" A resposta é $x^3$. Agora temos:
   $$
    3x^3+3x^2-9=3(x^3+\phantom{x^2}-\phantom{3}) 
   $$
   .

   Fazemos a pergunta "3 vezes o quê dá $3x^2$?" A resposta é $x^2$. Agora temos:
   $$
    3x^3+3x^2-9=3(x^3+x^2-\phantom{3}) 
   $$
   .

   Fazemos a pergunta "3 vezes o quê dá 9?" A resposta é 3. Agora temos:
   $$
    3x^3+3x^2-9=3(x^3+x^2-3) 
   $$
   .

Para verificar que isso está correto, multiplicar $3(x^3+x^2-3)$ pela distributiva deve dar a expressão original $3x^3+3x^2-9$. Verificamos isso, e dá certo.

**Exercício**

## Visualizando com Retângulos

Na Seção , aprendemos uma forma de multiplicar polinômios usando diagramas de retângulos. De forma semelhante, podemos fatorar um polinômio com um diagrama de retângulos.

Fatorando em Evidência o Máximo Divisor Comum Usando Retângulos

1. Coloque os termos em retângulos adjacentes. Pense nisso como rotular as áreas de cada retângulo.
2. Identifique o máximo divisor comum e marque a altura do retângulo geral com ele.
3. Marque a largura de cada retângulo com base na área e na altura de cada retângulo.
4. Como a área do retângulo geral é igual à sua largura vezes sua altura, a altura é um fator, e a soma das larguras é outro fator.

**Exemplo**

Vamos fatorar $12x^2+15x$, o mesmo polinômio do exemplo em Algoritmo , para que você possa comparar os dois estilos.

Então $12x^2+15x$ se fatora como $3x(4x+5)$.

## Mais Exemplos de Fatoração em Evidência do Fator Comum

Os exemplos anteriores não cobriram todas as nuances da fatoração em evidência do máximo divisor comum. Aqui estão mais alguns exemplos de fatoração que tentam fazer isso.

**Exemplo**

Fatore $-35m^5+5m^4-10m^3$.

Primeiro, identificamos o fator comum. O número 5 é o máximo divisor comum dos três coeficientes (que eram $-35$, 5 e $-10$) e também $m^3$ é a maior expressão que divide $m^5$, $m^4$ e $m^3$. Portanto, o máximo divisor comum é $5m^3$.

Neste exemplo, o termo principal é um número negativo. Quando isso acontece, adotaremos como prática comum tomar esse negativo como parte do máximo divisor comum. Então prosseguiremos fatorando em evidência $-5m^3$. Observe que os sinais mudam dentro dos parênteses.

$$
\begin{aligned}-35m^5\highlight{{}+{}}5m^4\highlight{{}-{}}10m^3&=-5m^3(\phantom{7m^2}\highlight{{}-{}}\phantom{m}\highlight{{}+{}}\phantom{2}) \\ &=-5m^3(7m^2-\phantom{m}+\phantom{2}) \\ &=-5m^3(7m^2-m+\phantom{2}) \\ &=-5m^3(7m^2-m+2)\end{aligned}
$$

**Exemplo**

Fatore $14-7n^2+28n^4-21n$.

Observe que os termos não estão em uma ordem padrão, com as potências de $n$ diminuindo conforme você lê da esquerda para a direita. Geralmente, é uma boa prática reorganizar os termos na ordem padrão primeiro.

$$
 14-7n^2+28n^4-21n=28n^4-7n^2-21n+14 
$$

.

O número 7 divide todos os coeficientes numéricos. Separadamente, nenhuma potência de $n$ faz parte do máximo divisor comum porque o termo 14 não tem fatores $n$. Então o máximo divisor comum é apenas 7. Prosseguimos fatorando-o em evidência:

$$
\begin{aligned}14-7n^2+28n^4-21n&=28n^4-7n^2-21n+14 \\ &=7\mathopen{}\left(4n^4-n^2-3n+2\right)\mathclose{}\end{aligned}
$$

**Exemplo**

Fatore $24ab^2+16a^2b^3-12a^3b^2$.

Há duas variáveis neste polinômio, mas isso não muda a estratégia de fatoração. O maior fator numérico entre os três termos é 4. A variável $a$ divide todos os três termos, e $b^2$ divide todos os três termos. Então temos:

$$
\begin{aligned}24ab^2+16a^2b^3-12a^3b^2 &=4ab^2\mathopen{}\left(\phantom{6}+\phantom{4ab}-\phantom{3a^2}\right)\mathclose{}</mrow> <mrow>&=4ab^2\mathopen{}\left(6+\phantom{4ab}-\phantom{3a^2}\right)\mathclose{}</mrow> <mrow>&=4ab^2\mathopen{}\left(6+4ab-\phantom{3a^2}\right)\mathclose{}</mrow> <mrow> &=4ab^2\mathopen{}\left(6+4ab-3a^2\right)\mathclose{}\end{aligned}
$$

**Exemplo**

Fatore $4m^2n-3xy$.

Não há fatores comuns nesses dois termos (a menos que você queira contar 1 ou $-1$, mas não contamos esses para fins de identificação de um máximo divisor comum). Nessa situação, podemos dizer que o polinômio é *primo* ou *irredutível*, e deixá-lo como está.

**Exemplo**

Fatore $-x^3+2x+18$.

Não há fatores comuns nesses três termos, e seria correto afirmar que este polinômio é primo ou irredutível. No entanto, como seu coeficiente principal é negativo, pode ser prudente fatorar em evidência um sinal negativo. Então, ele poderia ser fatorado como $-\mathopen{}\left(x^3-2x-18\right)\mathclose{}$. Observe que *todos* os termos são negados quando o sinal negativo principal é extraído.

##

**Exercício**

Dados dois termos, como você descreveria o "máximo divisor comum" entre eles?

**Exercício**

Se um polinômio simplificado tem quatro termos, e você fatora em evidência seu máximo divisor comum, quantos termos permanecerão dentro de um par de parênteses?

##
