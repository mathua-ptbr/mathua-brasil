# Equações


## O que são equações

Uma equação é uma afirmação matemática que estabelece que duas expressões assumem o mesmo valor, geralmente escrita na forma \( F(x) = G(x) \), em que uma ou mais variáveis atuam como incógnitas percorrendo algum conjunto especificado, como \( \mathbb{R} \) ou \( \mathbb{C} \). Resolver uma equação é determinar todo valor da variável, dentro do domínio apropriado, para o qual a igualdade se verifica. Muitas equações podem ser reorganizadas na forma:

\[
F(x) = 0
\]

uma representação que simplifica seu estudo, evidencia sua estrutura e fornece um quadro unificado para abordar diferentes métodos de resolução.

## A solução de uma equação

A solução de uma equação é qualquer valor das variáveis que torna a igualdade verdadeira. Dependendo da equação e de sua estrutura, o conjunto solução pode conter:

+ uma única solução  
+ várias soluções  
+ infinitas soluções  
+ nenhuma solução  

> Em alguns casos, como nas equações trigonométricas, o conjunto de soluções pode ser infinito porque as funções envolvidas são periódicas.

Em outros contextos, especialmente em equações polinomiais, exponenciais ou transcendentes, as soluções podem não estar nos números reais. Quando nenhum valor real satisfaz a equação, o ambiente natural passa a ser o plano complexo, onde as soluções ainda podem existir e ser interpretadas de forma significativa.

Um exemplo representativo é a equação do 2º grau com discriminante negativo, que não admite raízes reais, mas sempre tem duas soluções complexas conjugadas, como discutido em detalhe na página sobre equações do 2º grau com soluções complexas.

## Equações equivalentes e operações admissíveis

Duas equações são consideradas equivalentes se possuem conjuntos solução idênticos. O objetivo ao resolver uma equação é aplicar uma sequência de transformações que preservem essa equivalência, reduzindo assim a equação a uma forma mais simples na qual as soluções são imediatamente evidentes.

Certas operações garantem a obtenção de uma equação equivalente. Somar ou subtrair a mesma expressão em ambos os lados, ou multiplicar ambos os lados por uma constante não nula, não altera o conjunto solução. Essas manipulações formam a base da maioria das técnicas elementares de resolução. Como ilustração simples, a equação \( 2x + 4 = 0 \) é equivalente a \( x + 2 = 0 \), obtida dividindo ambos os lados por 2, e ambas as equações compartilham a única solução \( x = -2 \).

Outras operações podem romper a equivalência de maneiras menos óbvias. Multiplicar ambos os lados por uma expressão que envolve a variável pode introduzir soluções estranhas se a expressão se anular para algum valor de \( x \). De modo semelhante, elevar ambos os lados ao quadrado, técnica comum em equações irracionais, pode produzir soluções que satisfazem a equação transformada, mas não a original. Por outro lado, dividir ambos os lados por uma expressão com a variável pode eliminar soluções nos pontos em que a expressão se anula, fenômeno abordado em detalhe na discussão sobre perda de raízes.

## Equações algébricas

Equações algébricas são equações em que ambos os lados consistem inteiramente em polinômios. Um polinômio em uma variável é uma expressão formal da forma

\[
P(x) = a_{n}x^{n} + a_{n-1}x^{n-1} + \cdots + a_{1}x + a_{0}
\]

em que \( n \) é um número inteiro não negativo, os coeficientes \( a_0, a_1, \ldots, a_n \) pertencem a algum corpo fixo (tipicamente \( \mathbb{R} \) ou \( \mathbb{C} \)), e \( a_n \neq 0 \) quando \( n \geq 1 \). O número inteiro \( n \) é o grau do polinômio. Uma equação algébrica assume então a forma \( P(x) = Q(x) \), ou equivalentemente \( P(x) - Q(x) = 0 \), o que reduz o problema a encontrar as raízes de um único polinômio. As equações algébricas são classificadas de acordo com o grau do polinômio envolvido.

As equações lineares têm grau 1. Elas envolvem a variável elevada a nenhuma potência superior à primeira, e sua solução é sempre única quando o coeficiente líder é não nulo.

As equações do 2º grau têm grau 2 e assumem a forma padrão \( ax^2 + bx + c = 0 \), com \( a \neq 0 \). A natureza de suas soluções é governada pelo discriminante \( \Delta = b^2 - 4ac \).

+ Se \( \Delta > 0 \) há duas soluções reais distintas.
+ Se \( \Delta = 0 \) há uma solução real repetida.
+ Se \( \Delta < 0 \) as soluções são um par de complexos conjugados.

As equações do 3º grau têm grau 3 e assumem a forma geral \( ax^3 + bx^2 + cx + d = 0 \). Pelo Teorema Fundamental da Álgebra, todo polinômio de grau \( n \) com coeficientes em \( \mathbb{C} \) tem exatamente \( n \) raízes em \( \mathbb{C} \), contadas com multiplicidade. Uma equação do 3º grau tem, portanto, exatamente três raízes em \( \mathbb{C} \), que podem ser todas reais, ou uma real e duas complexas conjugadas.

Equações de grau superior a três seguem o mesmo princípio: uma equação polinomial de grau \( n \) tem exatamente \( n \) raízes em \( \mathbb{C} \), contadas com multiplicidade, embora fórmulas explícitas para as raízes em termos de radicais existam apenas para graus até quatro, fato tornado preciso pela teoria de Galois.

Entre as equações de grau mais alto, as equações binomiais e trinomiais merecem atenção especial. São equações de grau maior que dois que contêm apenas dois ou três termos distintos, respectivamente, e frequentemente podem ser resolvidas por substituição ou por fatoração em polinômios de grau inferior.

## Equações racionais

Equações racionais são equações que contêm pelo menos uma expressão fracionária cujo numerador e denominador são polinômios. Em sua forma mais geral, envolvem uma razão de polinômios em ambos os lados e sempre podem ser reduzidas à forma

\[
\frac{P(x)}{Q(x)} = 0
\]

transferindo todos os termos para um lado e combinando-os sobre um denominador comum, com a restrição de que \( Q(x) \neq 0 \). Uma abordagem padrão é eliminar os denominadores multiplicando ambos os lados pelo mínimo múltiplo comum de todos os denominadores da equação, transformando assim o problema em uma equação polinomial.

> Esse passo, no entanto, exige atenção cuidadosa: qualquer valor que anule um denominador deve ser excluído do conjunto solução desde o início, e as soluções candidatas obtidas após a eliminação devem ser verificadas em relação a esses valores excluídos.

## Equações irracionais

Equações irracionais têm variáveis dentro de um radical. Tipicamente, tais equações têm um radical, por exemplo:

\[
\sqrt[n]{\\,f(x)\\,} = g(x)
\]

em que \( f(x) \) e \( g(x) \) são polinômios com coeficientes reais, e a técnica padrão consiste em isolar o radical e elevar ambos os lados à \( n \)-ésima potência para eliminá-lo. Quando a equação contém mais de um radical, esse processo deve ser aplicado iterativamente. Após cada passo, um novo radical é isolado, e o procedimento é repetido até que nenhum permaneça. Cada vez que ambos os lados são elevados a uma potência, a transformação não preserva a equivalência e pode introduzir soluções estranhas.

É necessário, portanto, verificar cada solução candidata na equação original, e essa exigência torna-se cada vez mais importante à medida que o número de radicais aumenta.

## Equações com valor absoluto

Equações com valor absoluto são equações em que a incógnita aparece dentro de uma expressão de valor absoluto. O caso mais simples assume a forma \( |x| = a \), em que \( a \) é uma constante real, e seu conjunto solução depende inteiramente do sinal de \( a \).

+ Se \( a > 0 \), a equação tem exatamente duas soluções, \( x = a \) e \( x = -a \), pois ambos os valores têm a mesma distância da origem na reta real.
+ Se \( a = 0 \), a única solução é \( x = 0 \), pois o valor absoluto de um número real se anula se e somente se o próprio número é zero.
+ Se \( a < 0 \), a equação não tem solução em \( \mathbb{R} \), porque o valor absoluto é, por definição, não negativo e não pode ser igual a uma constante negativa.

> Equações com valor absoluto que contêm expressões polinomiais ou racionais frequentemente exigem análise de casos com base no sinal da expressão interna. É essencial verificar que cada solução candidata satisfaz a equação original, pois o procedimento de separação em casos pode introduzir soluções estranhas.

## Equações transcendentes

Equações transcendentes são equações em que uma ou mais variáveis aparecem dentro de funções transcendentes, como funções exponenciais, logarítmicas ou trigonométricas, que não podem ser expressas como combinações finitas de operações algébricas. Essas equações vão além das formas polinomiais ou racionais e frequentemente resistem à solução em forma fechada: em muitos casos não existe fórmula explícita para as raízes, e é preciso recorrer a métodos numéricos para aproximá-las.

Equações logarítmicas são equações que envolvem uma variável dentro de uma expressão logarítmica, como \( 2\log_2{(2 - x)^2} = 0 \). Essas equações são tipicamente resolvidas aplicando propriedades dos logaritmos, como a regra da potência, as regras do produto e do quociente, ou a fórmula de mudança de base, para simplificar a expressão e isolar a variável.

Equações exponenciais são equações em que a variável aparece no expoente de uma expressão exponencial. Elas tipicamente envolvem formas como \( a^x = b \), em que \( a \) e \( b \) são constantes e \( x \) é a incógnita.

Equações trigonométricas são equações que envolvem funções trigonométricas periódicas como \( \sin(x) \), \( \cos(x) \) ou \( \tan(x) \) contendo uma variável. Devido à natureza periódica dessas funções, as equações trigonométricas frequentemente têm infinitas soluções.

## Sistemas de equações

Um sistema de equações surge quando múltiplas equações devem ser satisfeitas simultaneamente pelo mesmo conjunto de incógnitas. Tal sistema consiste em duas ou mais equações envolvendo as mesmas variáveis, e uma solução é qualquer atribuição de valores a essas variáveis que satisfaça todas as equações ao mesmo tempo. Os sistemas podem ser classificados como lineares ou não lineares com base na forma de suas equações. A análise desses sistemas frequentemente exige técnicas avançadas além das usadas para equações isoladas, incluindo substituição, eliminação ou métodos matriciais para sistemas lineares.
