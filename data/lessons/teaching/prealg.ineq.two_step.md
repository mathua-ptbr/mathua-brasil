> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Resolvendo Inequações Lineares com Várias Etapas

Resolvemos inequações na seção em que era necessária apenas uma etapa para isolar a variável. Agora vamos trabalhar com inequações que precisam de mais de uma etapa.

## Resolvendo Inequações com Várias Etapas

Ao resolver uma inequação linear, seguimos quase exatamente os mesmos passos do Processo. Uma diferença é que, quando multiplicamos ou dividimos por um número negativo em ambos os lados de uma inequação, o sentido do símbolo de desigualdade deve ser invertido. A outra diferença é que verificar um conjunto solução exige mais esforço.

Passos para Resolver Inequações Lineares

**Exemplo**

Resolva para $t$ a inequação $-3t+5\geq11$. Escreva o conjunto solução tanto na notação de conjunto quanto na notação de intervalo.

Vamos lidar com isso de forma muito parecida com o que faríamos com uma equação, pelo menos na primeira etapa.

$$
\begin{aligned}-3t+5&\geq11 \\ -3t+5\subtractright{5}&\geq11\subtractright{5} \\ -3t&\geq6 \\ \divideunder{-3t}{-3}&\mathbin{\secondhighlight{\le}}\divideunder{6}{-3} \\ t&\leq-2\end{aligned}
$$

Observe que, ao dividirmos ambos os lados da inequação por $-3$, tivemos que inverter o sentido do símbolo de desigualdade. Neste ponto, pensamos que o conjunto solução na notação de conjunto é $\{t\mid t\leq-2\}$, e o conjunto solução na notação de intervalo é $(-\infty,-2]$.

Como há infinitas soluções, é impossível verificá-las todas literalmente. Acreditamos que todos os valores de $t$ para os quais $t\leq-2$ são soluções. Verificamos que um número menor que $-2$ (qualquer número, à sua escolha) satisfaz a inequação. *E* que $-2$ satisfaz a inequação. *E* que um número maior que $-2$ (qualquer número, à sua escolha) *não* satisfaz a inequação. Escolhemos verificar os valores $-10$, $-2$ e 0.

$$
\begin{aligned}&& -3t+5&\ge11& & \\ -3(\substitute{-10})+5&\wonder{\geq}11& -3(\substitute{-2})+5&\wonder{\geq}11& -3(\substitute{0})+5&\wonder{\geq}11 \\ 30+5&\wonder{\geq}11& 6+5&\wonder{\geq}11& 0+5&\wonder{\geq}11 \\ 35&\confirm{\geq}11& 11&\confirm{\geq}11& 5&\reject{\geq}11\end{aligned}
$$

Assim, tanto $-10$ quanto $-2$ são soluções, como esperado, enquanto 0 não é. Isso é evidência de que nosso conjunto solução está correto. Fazer essas verificações nos ajudaria a detectar um erro, caso tivéssemos cometido algum. Embora certamente leve tempo e espaço para fazer três verificações como essas, isso tem seu valor.

**Exemplo**

Resolva para $z$ a inequação $(6z+5)-(2z-3)\gt-12$. Escreva o conjunto solução tanto na notação de conjunto quanto na notação de intervalo.

Aqui, nossa primeira etapa será simplificar o lado esquerdo.

$$
\begin{aligned}(6z+5)-(2z-3)&\gt-12 \\ 6z+5-2z+3&\gt-12 \\ 4z+8&\gt-12 \\ 4z+8\subtractright{8}&\gt-12\subtractright{8} \\ 4z&\gt-20 \\ \divideunder{4z}{4}&\gt\divideunder{-20}{4} \\ z&\gt -5\end{aligned}
$$

Observe que dividimos ambos os lados da inequação por 4 e, como esse é um número positivo, *não* precisamos inverter o sentido do símbolo de desigualdade. Neste ponto, pensamos que o conjunto solução na notação de conjunto é $\{z\mid z\gt-5\}$, e o conjunto solução na notação de intervalo é $(-5,\infty)$.

Como há infinitas soluções, é impossível verificá-las todas literalmente. Acreditamos que todos os valores de $z$ para os quais $z\gt-5$ são soluções. Verificamos que um número menor que $-5$ (qualquer número, à sua escolha) *não* satisfaz a inequação. *E* que $-5$ *não* satisfaz a inequação. *E* que um número maior que $-5$ (qualquer número, à sua escolha) *satisfaz* a inequação. Escolhemos verificar os valores $-10$, $-5$ e 0.

$$
\begin{aligned}(6(\substitute{-10})+5)-(2(\substitute{-10})-3)&\wonder{\gt}-12 \\ (-60+5)-(-20-3)&\wonder{\gt}-12 \\ -55-(-23)&\wonder{\gt}-12 \\ -32&\reject{\gt}-12\end{aligned}
$$

$$
\begin{aligned}(6(\substitute{-5})+5)-(2(\substitute{-5})-3)&\wonder{\gt}-12 \\ (-30+5)-(-10-3)&\wonder{\gt}-12 \\ -25-(-13)&\wonder{\gt}-12 \\ -12&\reject{\gt}-12\end{aligned}
$$

$$
\begin{aligned}(6(\substitute{0})+5)-(2(\substitute{0})-3)&\wonder{\gt}-12 \\ (0+5)-(0-3)&\wonder{\gt}-12 \\ 5-(-3)&\wonder{\gt}-12 \\ 8&\confirm{\gt}-12\end{aligned}
$$

Assim, tanto $-10$ quanto $-5$ não são soluções, como esperado, enquanto 0 é uma solução. Isso é evidência de que nosso conjunto solução está correto. O conjunto solução na notação de conjunto é $\{z\mid z\gt-5\}$. O conjunto solução na notação de intervalo é $(-5,\infty)$.

**Exercício**

## Aplicações

**Exemplo**

Problema de Taxa

Quando um experimento começou, a pressão dentro de um recipiente de gás era de 4,2 atm (uma atm é a pressão padrão do ar ao nível do mar). À medida que o recipiente era aquecido, a pressão aumentava 0,7 atm por minuto. A pressão máxima que o recipiente suporta é de 21,7 atm. O aquecimento deve ser interrompido assim que a pressão atingir 21,7 atm. Em que intervalo de tempo o recipiente esteve em estado seguro (ou seja, a pressão era menor ou igual a 21,7 atm)?

Esta é uma situação em que algo tinha um valor inicial (a pressão começa em 4,2 atm) e depois variou a uma taxa constante (aumentou 0,7 atm por minuto). Assim, podemos usar a fórmula do modelo de taxa. Exceto que não estamos exatamente interessados na pressão *igual* ao valor final de 21,7 atm. Em vez disso, perguntamos quando a pressão era *menor ou igual a* 21,7 atm. Então temos a inequação:

$$
\begin{aligned}0{,}7t+4{,}2&\leq21{,}7 \\ 0{,}7t+4{,}2\subtractright{4{,}2}&\leq21{,}7\subtractright{4{,}2} \\ 0{,}7t&\leq17{,}5 \\ \divideunder{0{,}7t}{0{,}7}&\leq\divideunder{17{,}5}{0{,}7} \\ t&\leq25\end{aligned}
$$

Em resumo, o recipiente esteve seguro enquanto $t\leq25$. Supondo que o tempo $t$ também deva ser maior ou igual a zero, isso significa $0\leq t\leq 25$. Podemos escrever isso como o intervalo de tempo $[0,25]$. Assim, o recipiente esteve seguro entre 0 minuto e 25 minutos.

**Exemplo**

Problema de Porcentagem

A população de um certo país cresceu $7\%$ ao longo da última década. Uma cidade desse país também cresceu em população, mas não tão rápido quanto o país como um todo. Sua população atual é $22.341$. Qual poderia ter sido sua população há dez anos?

Seja $x$ a população da cidade há dez anos. Se a cidade tivesse crescido $7\%$, então sua população seria $x + 0{,}07x$. Mas, como na verdade ela cresceu menos que $7\%$ por década, $x + 0{,}07x$ resultaria em mais do que a população atual da cidade, $22.341$. Então temos a inequação:

$$
\begin{aligned}x + 0{,}07x&\gt22341 \\ 1{,}07x&\gt22341 \\ \divideunder{1{,}07x}{1{,}07}&\gt\divideunder{22341}{1{,}07} \\ x&\gt20879{,}4\ldots\end{aligned}
$$

Assim, a população da cidade há dez anos era de pelo menos 20880.

##

**Exercício**

Ao resolver uma inequação, quais são as condições em que você deve inverter o sentido do símbolo de desigualdade?

**Exercício**

Como o conjunto solução de uma inequação linear é diferente do conjunto solução de uma equação linear?

**Exercício**

Se você quiser verificar seu conjunto solução de uma inequação linear, o que exatamente você vai fazer?

##
