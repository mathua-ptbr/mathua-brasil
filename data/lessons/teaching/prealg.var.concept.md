> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Variáveis e Cálculo do Valor de Expressões

Variáveis e expressões são os blocos de construção básicos para escrever álgebra. Nesta seção, exploramos como usá-las.

## Introdução às Variáveis

Quando queremos representar uma quantidade desconhecida ou uma quantidade cujo valor pode mudar, usamos uma *variável*. Por exemplo, se você quiser escrever sobre o consumo de combustível de automóveis, você poderia usar o símbolo "$g$" como uma variável para representar o consumo de combustível de um carro. O consumo de combustível $g$ pode ser $25\,\text{milhasporgalão}$ (milhas por galão) para um carro, $30\,\text{milhasporgalão}$ para outro carro, ou outros valores para outros carros. Pode ser uma coisa para o seu carro quando era novo, e outra coisa dez anos depois.

Como estamos usando uma variável, podemos discutir o consumo de combustível de Honda Civics, Ford Explorers e todos os outros modelos ao mesmo tempo, mesmo que esses modelos tenham cada um o seu próprio consumo de combustível.

Quando as variáveis representam grandezas físicas, é bom usar letras que representem claramente essas grandezas. Por exemplo, é sensato usar $g$ para o consumo de **g**asolina. Isso ajuda as pessoas que leem sua escrita matemática a entendê-la melhor. É comum usar $x$, $y$ e $z$ para variáveis quando não há contexto que sugira algo mais significativo como $g$. Você pode ver a variável $x$ com bastante frequência.

É importante deixar claro qual unidade de medida acompanha uma variável. Com o consumo de combustível $g$, se todos concordarmos em usar $\text{milhasporgalão}$ como suas unidades, então $g$ pode ser um espaço reservado para 25, 30, etc. Por outro lado, se decidirmos usar $\text{quilômetrosporlitro}$ (quilômetros por litro) como unidades, essas quantidades seriam 10,6, 12,7, etc. Portanto, é importante informar aos leitores que $g$ representa o consumo de combustível em *milhas por galão* ou *quilômetros por litro* ou o que for o caso.

Às vezes, as unidades que devemos usar para uma variável são sugeridas indiretamente. Por exemplo, se nos dizem que um carro usou tantos *litros* de combustível depois de percorrer tantos *quilômetros*, então devemos medir o consumo de combustível em $\text{quilômetrosporlitro}$, não em $\text{milhasporgalão}$.

**Exercício**

Nomeando Variáveis

Remi está estudando o perfil demográfico de estudantes universitários, incluindo suas idades. Seja  a idade de um estudante, medida em .

Solução

A quantidade desconhecida é a idade, que geralmente medimos em anos. Então poderíamos dizer "Seja $a$ a idade de um estudante, medida em anos."

Luka precisa dirigir de Portland, OR até Boise, ID. Seja  a quantidade de tempo decorrido desde que Luka saiu de Portland, medida em .

Solução

A quantidade de tempo decorrido é a quantidade desconhecida. Como esta é uma viagem de carro de Portland a Boise, faz sentido medi-la em horas, não em minutos ou semanas. Então poderíamos dizer "Seja $t$ a quantidade de tempo decorrido desde que Luka saiu de Portland, medida em horas."

Há um número que você vai triplicar, depois adicionar cinco, e então tirar a raiz quadrada. Seja  esse número.

Solução

O número que estamos discutindo não tem nenhum contexto físico, então escolhemos usar a variável genérica $x$ para representá-lo.

## Expressões Algébricas

Qualquer combinação de variáveis e números usando operações aritméticas (como adição, multiplicação, etc.) é uma *expressão algébrica*. Os seguintes são exemplos de expressões algébricas:

$$
 x+1\qquad 2\ell+2w\qquad\frac{\sqrt{x}}{y+1}\qquad nRT 
$$

Observe que esta definição de "expressão algébrica" *não* inclui nada com um sinal de igual ($=$). A ideia de uma *equação* (que tem um sinal de igual) é discutida na seção .

**Exemplo**

A expressão:

$$
 \frac{5}{9}(F - 32) 
$$

converte uma temperatura em graus Fahrenheit para graus Celsius. Para fazer isso, precisamos de uma temperatura em Fahrenheit, $F$. Então podemos *calcular o valor* da expressão. Isso significa substituir sua(s) variável(is) por números específicos e encontrar o resultado como um único número simplificado.

Vamos converter a temperatura $89^{\circ}F$ para a escala Celsius calculando o valor da expressão. Para fazer isso, *substituímos* o número 89 no lugar da variável $F$.

$$
\begin{aligned}\frac{5}{9}(\substitute{89} - 32)&=\frac{5}{9}(57) &&\text{Revise a ordem das operações em }\text{.} \\ &=\frac{285}{9} &&\text{Revise a multiplicação de frações em }\text{.} \\ &\approx 31,67\end{aligned}
$$

Isso nos mostra que $89^{\circ}F$ é aproximadamente o mesmo que $31,67^{\circ}C$.

**Atenção**

Vocabulário

Os passos no exemplo  não são "resolver", no que diz respeito ao vocabulário da álgebra. "Resolver" é uma palavra que você pode querer usar porque no inglês cotidiano você está "encontrando uma resposta". No entanto, em álgebra, há um significado especial para o termo "resolver" que é discutido na seção . Aqui, quando substituímos valores nas variáveis e então calculamos o resultado, estamos "calculando o valor de uma expressão", não resolvendo nada.

**Exercício**

Converter Temperatura

Tente calcular o valor da expressão de temperatura por conta própria.

Se uma temperatura é $50^{\circ}F$, qual é essa temperatura em Celsius?

Solução

$$
\begin{aligned}[t] \frac{5}{9}(\substitute{50} - 32)&=\frac{5}{9}(18)\\ &=\frac{5}{1}(2)=10 \end{aligned}
$$

Então $50^{\circ}F$ é equivalente a $10^{\circ}C$.

Se uma temperatura é $-20^{\circ}F$, qual é essa temperatura em Celsius?

Solução

$$
\begin{aligned}[t] \frac{5}{9}(\substitute{-20} - 32)&=\frac{5}{9}(-52)\\ &=-\frac{260}{9}\approx-28,89 \end{aligned}
$$

Então $-20^{\circ}F$ é equivalente a aproximadamente $-28,89^{\circ}C$.

**Exemplo**

Altura e Profundidade de Degraus

Ao construir uma escada, você quer que a altura e a profundidade sejam consistentes de um degrau para o próximo.

Uma convenção entre empreiteiros é que a profundidade de um degrau de escada, em centímetros, é dada por $44,45-h$ onde $h$ é a altura em centímetros.

Determine a profundidade de cada degrau de uma escada onde a altura é $17,78\,\text{cm}$.

Substituímos 17,78 por $h$:

$$
\begin{aligned}44,45-\substitute{17,78}&=26,67\end{aligned}
$$

. Então a profundidade é $26,67\,\text{cm}$.

Uma escada precisa cobrir uma altura total de $274,32\,\text{cm}$. Qual é um número razoável de degraus que ela deve ter? O que isso significará para a altura de cada degrau? Qual será a profundidade de cada degrau?

Há mais de uma boa resposta, mas se houver 12 degraus, então a altura de cada degrau será $\frac{274,32}{12}$ centímetros, ou $22,86\,\text{cm}$. E isso significa que a profundidade de cada degrau é encontrada substituindo 22,86 por $h$:

$$
\begin{aligned}44,45-\substitute{22,86}&=21,59\end{aligned}
$$

. Então cada degrau teria uma profundidade de $21,59\,\text{cm}$.

**Exercício**

Altura e Profundidade de Degraus

**Exercício**

Aluguéis Crescentes

De acordo com este modelo, qual era o aluguel mediano de uma unidade residencial no Oregon em 2010?

Solução

De acordo com este modelo, qual era o aluguel mediano de uma unidade residencial no Oregon em 2020?

Solução

De acordo com este modelo, qual será o aluguel mediano de uma unidade residencial no Oregon em 2030?

Solução

## Calculando o Valor de Expressões com Expoentes, Valor Absoluto e Radicais

Expressões algébricas podem ter expoentes, barras de valor absoluto e radicais. Isso não muda a abordagem básica para calculá-las.

**Exemplo**

Velocidade de um Tsunami

A velocidade de um tsunami (em metros por segundo) pode ser modelada por $\sqrt{9,8d}$, onde $d$ é a profundidade do tsunami (em metros). Determine a velocidade de um tsunami que tem uma profundidade de $30\,\text{m}$ com quatro algarismos significativos.

Usando $d=30$, encontramos:

$$
\begin{aligned}\sqrt{9,8(\substitute{30})}&=\sqrt{294}&&\text{Revise a ordem das operações em }\text{.} \\ &\approx \overbrace{17,14}^{\text{quatro}}6428\ldots&&\text{Revise a raiz quadrada em }\text{.}\end{aligned}
$$

A velocidade do tsunami com uma profundidade de $30\,\text{m}$ é cerca de $17,15\,\text{m}/\text{s}$.

Temos calculado o valor de expressões, mas podemos calcular o valor de fórmulas da mesma maneira. Uma *fórmula* tem um sinal de igual com uma expressão à direita. À esquerda do sinal de igual, há uma variável que representa o resultado. Por exemplo, poderíamos escrever a fórmula $s=\sqrt{9,8d}$ para a velocidade de um tsunami do exemplo .

**Exercício**

Altura da Tenda

Quando você está a 1,5 $\text{m}$ do lado oeste, a altura é .

Solução

Quando você está a 0,76 $\text{m}$ do lado oeste, a altura é .

Solução

**Exercício**

Pagamentos de Hipoteca

**Atenção**

Arredondar Demais

Você pode ter notado na explicação do exercício  que durante os cálculos, muitas casas decimais foram registradas em cada passo. Acompanhar muitas casas decimais pode ser importante, dependendo do que você está buscando. Se você arredondar no meio do seu trabalho, você terá alterado os números um pouco do que eles *realmente* deveriam ser. À medida que o cálculo continua, esse pequeno erro pode se tornar cada vez maior, deixando você com um resultado final que está muito longe do correto. Então a melhor prática é manter muitas casas decimais em todos os seus cálculos, e então no final você pode arredondar mais se for apropriado.

## Calculando o Valor de Expressões com Números Negativos

Quando substituímos números negativos em uma expressão, é importante usar parênteses ao redor deles, senão é fácil esquecer que um número *negativo* está sendo elevado a uma potência.

**Exemplo**

Calcule o valor de $x^2$ para $x=-2$.

Substituímos:

$$
\begin{aligned}x^2&=(\substitute{-2})^2 \\ &=4 \\ x^2&=-2^2\qquad\text{incorreto!} \\ &=-4\end{aligned}
$$

A expressão original $x^2$ pega $x$ e o eleva ao quadrado, então queremos fazer a mesma coisa com o número $-2$. Mas com a expressão incorreta $-2^2$, o número $-2$ não está sendo elevado ao quadrado. Um expoente tem prioridade maior que a negação na ordem das operações, então $-2^2$ é o mesmo que $-\left(2^2\right)$, e o número errado está sendo elevado ao quadrado. Com $(-2)^2$ o número $-2$ está sendo elevado ao quadrado, que é o que queremos.

Então é sensato sempre usar parênteses ao substituir um número negativo.

**Exercício**

Expressões com Múltiplas Variáveis

$x^3y^2$

Solução

$$
\begin{aligned}[t] (\substitute{-2})^3(\substitute{-5})^2&=(-8)(25)\\ &=-200 \end{aligned}
$$

$(-2x)^3$

Solução

$$
\begin{aligned}[t] (-2(\substitute{-2}))^3&=(4)^3\\ &=64 \end{aligned}
$$

$-3x^2y$

Solução

$$
\begin{aligned}[t] -3(\substitute{-2})^2(\substitute{-5})&=-3(4)(-5)\\ &=60 \end{aligned}
$$

##

**Exercício**

Qual é uma razão para querer usar uma letra diferente de $x$, $y$ ou $z$ como uma variável?

**Exercício**

Qual é a diferença entre uma "expressão algébrica" e uma "fórmula", conforme essas coisas foram descritas nesta seção? (Outros recursos matemáticos podem definir esses termos de maneira diferente.)

**Exercício**

Com o que você deve tomar cuidado ao substituir um número negativo em uma variável?

##
