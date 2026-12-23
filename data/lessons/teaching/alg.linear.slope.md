> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Coeficiente angular

Na Seção , vimos que uma taxa de variação constante e uniforme entre pontos significa que existe uma relação linear entre $x$ e $y$. Uma taxa de variação constante e uniforme tem um nome especial, *coeficiente angular*, e vamos explorar o coeficiente angular com mais detalhes nesta seção.

## O que é coeficiente angular?

*Entre pontos sucessivos, a taxa de variação é sempre $1/2$.*

**Definição**

Coeficiente angular

Quando $x$ e $y$ são duas variáveis em que a taxa de variação entre quaisquer dois pontos é a mesma, não importando quais dois pontos sejam usados, chamamos essa taxa de variação comum de *coeficiente angular*. Como ter uma taxa de variação constante significa que o gráfico será uma reta, ele também é chamado de *coeficiente angular da reta*.

Considerando a definição de taxa de variação , isso significa que quando $x$ e $y$ são duas variáveis em que a taxa de variação entre dois pontos é sempre a mesma, então você pode calcular o coeficiente angular, $m$, encontrando dois pontos distintos $(x_1,y_1)$ e $(x_2,y_2)$ e calculando

$$
 m=\frac{\text{variação em y}}{\text{variação em x}}=\frac{\Delta y}{\Delta x}=\frac{y_2-y_1}{x_2-x_1} 
$$

.

Um coeficiente angular é uma taxa de variação. Então, se houver unidades para as variáveis horizontal e vertical, haverá unidades para o coeficiente angular. O coeficiente angular será medido em $\frac{\text{unidades verticais}}{\text{unidades horizontais}}$. Se o coeficiente angular for diferente de zero, dizemos que existe uma *relação linear* entre $x$ e $y$. Quando o coeficiente angular é 0, dizemos que $y$ é *constante* em relação a $x$.

Aqui estão alguns cenários com coeficientes angulares diferentes. Ao ler cada cenário, observe como o coeficiente angular é mais significativo com unidades.

- Se uma árvore cresce 0,75 metro por ano, sua taxa de variação em altura é a mesma de ano para ano. Então a altura e o tempo têm uma relação linear em que o coeficiente angular é $0{,}75\,\text{m}/$.
- Se uma empresa perde 2 milhões de reais por ano, sua taxa de variação nos fundos de reserva é a mesma de ano para ano. Então os fundos de reserva da empresa e o tempo têm uma relação linear em que o coeficiente angular é $-2$ milhões de reais por ano.
- Se Sakura é uma adulta que parou de crescer, sua taxa de variação em altura é a mesma de ano para ano---é zero. Então o coeficiente angular é $0\,\text{cm}/$. A altura de Sakura é constante em relação ao tempo. Como o coeficiente angular é zero, não dizemos que a altura de Sakura e o tempo têm uma relação linear.

**Observação**

Uma frase útil para lembrar a definição de coeficiente angular é "elevação sobre deslocamento". Aqui, "elevação" se refere à "variação em $y$", e "deslocamento" se refere à "variação em $x$". Cuidado. Como mencionado anteriormente, em matemática a direção horizontal vem *primeiro*. A frase "elevação sobre deslocamento" pode dar a impressão de que a direção vertical vem primeiro, mas isso é enganoso. (É um pouco estranho de dizer, mas a frase "deslocamento sob elevação" coloca a variação horizontal primeiro.)

**Exemplo**

A poupança de Yara

Em 31 de dezembro, Yara tinha apenas $$\$50$$ em sua conta poupança. Para o ano novo, ela decidiu depositar $$\$20$$ em sua conta poupança a cada semana, sem retirar nenhum dinheiro da conta. Yara mantém sua decisão, e o saldo de sua conta aumenta de forma constante em $$\$20$$ a cada semana. Essa é uma taxa de variação constante, então o saldo de sua conta tem uma relação linear com o tempo, e o coeficiente angular é $20\, \frac{\text{reais}}{\text{sem}}$.

Podemos modelar o saldo, $y$ (medido em reais), na conta poupança de Yara $x$ semanas depois que ela começou a fazer depósitos, com uma equação. Como Yara começou com $$\$50$$ e adiciona $$\$20$$ a cada semana, então $x$ semanas depois que ela começou a fazer depósitos,

$$
 y = 50 + 20x 
$$

onde $y$ é um valor em reais. Observe que o coeficiente angular, $20\,\frac{\text{reais}}{\text{sem}}$, é usado como o multiplicador de $x$, o número de semanas que se passaram.

Também podemos examinar a poupança de Yara usando uma tabela como na figura .

*A poupança de Yara*

Nas primeiras linhas da tabela, vemos que quando $x$ aumenta em 1 (semana), então $y$ aumenta em 20 (reais). A taxa de variação de linha para linha é $\frac{20\,\text{reais}}{1\,\text{sem}} = 20\,\frac{\text{reais}}{\text{sem}}$, que já sabemos ser o coeficiente angular. Em qualquer tabela que mostre uma relação linear, sempre que $x$ aumenta em 1 unidade, $y$ aumentará pelo coeficiente angular.

Nas linhas seguintes, observe que a variação em $x$ é maior que 1, mas a variação em $y$ também é maior que 20. As variações em $y$ cresceram proporcionalmente às variações em $x$, e isso mantém a *taxa* de variação constante. Olhando em particular para as duas últimas linhas da tabela, vemos que $x$ aumenta em 5 e $y$ aumenta em 100, o que dá uma taxa de variação $\frac{100\,\text{reais}}{5\,\text{sem}} = 20\,\frac{\text{reais}}{\text{sem}}$, que é mais uma vez o valor do coeficiente angular.

Em um gráfico da poupança de Yara, podemos "ver" as taxas de variação entre linhas consecutivas da tabela usando *triângulos de coeficiente angular*. Esses são triângulos retângulos que mostram como se mover horizontalmente e depois verticalmente para ir de um ponto a outro.

*A poupança de Yara*

Todo triângulo de coeficiente angular no gráfico da poupança de Yara tem os mesmos ângulos, mesmo que alguns sejam maiores que outros. Isso porque a razão entre a variação vertical e a variação horizontal é sempre $20\, \frac{\text{reais}}{\text{sem}}$. Em qualquer gráfico de qualquer reta inclinada, podemos desenhar um triângulo de coeficiente angular e calcular o coeficiente angular como "elevação sobre deslocamento".

**Nota**

Triângulos de coeficiente angular acima

É claro que poderíamos desenhar um triângulo de coeficiente angular no lado superior de uma reta. Esse triângulo de coeficiente angular funciona igualmente bem para identificar "elevação" e "deslocamento", mas enfatiza a variação vertical antes da horizontal. Para consistência com as convenções matemáticas, geralmente desenharemos triângulos de coeficiente angular que mostram a variação horizontal primeiro, seguida da variação vertical, como na figura .

*A poupança de Yara*

**Exemplo**

O gráfico a seguir de uma reta modela a quantidade de combustível, em litros, no tanque de combustível de Kiran enquanto ele dirige seu carro. Encontre o coeficiente angular da reta e interprete seu significado nesse contexto.

*Quantidade de combustível no tanque de Kiran*

Para encontrar o coeficiente angular de uma reta usando seu gráfico, primeiro identificamos dois pontos nela e depois desenhamos um triângulo de coeficiente angular. Naturalmente, queremos escolher dois pontos cujas coordenadas $x$ e $y$ sejam fáceis de identificar exatamente com base no gráfico. Escolhemos os dois pontos onde $x=3$ e $x=6$, porque estão exatamente sobre cruzamentos de linhas da grade:

*Um bom triângulo de coeficiente angular*

Observe que a *variação* em $y$ é negativa, porque a quantidade de combustível está diminuindo. Como escolhemos pontos com coordenadas inteiras, podemos calcular facilmente o coeficiente angular:

$$
 \text{coeficiente angular}=\frac{-2\,\text{litros}}{3\,\text{horas}}=-\frac{2}{3}\,\frac{\text{L}}{\text{h}} 
$$

. No contexto dado, esse coeficiente angular implica que o combustível no tanque está *diminuindo* à taxa de $\frac{2}{3}\,\text{L/h}$. Como esse coeficiente angular está escrito como uma fração, outra forma de entendê-lo é que Kiran está usando 2 litros de combustível a cada 3 horas.

**Exercício**

**Exercício**

## Comparando coeficientes angulares

É útil entender quando mais de uma reta com coeficientes angulares diferentes aparece no mesmo sistema de coordenadas.

**Exemplo**

Effie, Ivan e Cleo estão em uma corrida a pé. A figura modela a distância que cada um percorreu nos primeiros segundos. Cada corredor leva um segundo para acelerar até sua velocidade de corrida, mas depois corre a uma velocidade constante. Então eles estão viajando com uma taxa de variação constante, e as partes retas de seus gráficos têm um coeficiente angular. Encontre o coeficiente angular de cada reta e interprete seu significado nesse contexto. Que comparações você pode fazer com esses corredores?

*Uma corrida a pé de três participantes*

Vamos desenhar triângulos de coeficiente angular para encontrar o coeficiente angular de cada reta.

*Encontre o coeficiente angular de cada reta*

Usando a equação do coeficiente angular , temos:

- O coeficiente angular de Effie é $\frac{8\,\text{m}}{3\,\text{s}}\approx2{,}666\,\frac{\text{m}}{\text{s}}$.
- O coeficiente angular de Ivan é $\frac{7\,\text{m}}{2\,\text{s}}=3{,}5\,\frac{\text{m}}{\text{s}}$.
- O coeficiente angular de Cleo é $\frac{8\,\text{m}}{2\,\text{s}}=4\,\frac{\text{m}}{\text{s}}$.

Em um gráfico de distância por tempo, o coeficiente angular de uma reta representa a velocidade. Os coeficientes angulares nesses exemplos e as velocidades de corrida desses corredores são medidos em $\text{m}/$. Uma relação que podemos ver é que quanto mais inclinada for uma reta, maior será o coeficiente angular. Isso faz sentido porque, a cada segundo que passa, o corredor mais rápido percorre uma distância maior, tornando a altura do triângulo de coeficiente angular maior. Isso significa que podemos dizer que Cleo é o corredor mais rápido (e Effie é o mais lento) apenas comparando os coeficientes angulares $4>3{,}5>2{,}666$.

**Exercício**

Corrida leve no Monte Hood

Qual é o coeficiente angular do primeiro segmento?

Solução

Qual é o coeficiente angular do segundo segmento?

Solução

Qual é o coeficiente angular do terceiro segmento?

Solução

Algumas propriedades importantes são demonstradas no exercício .

**Fato**

A relação entre o coeficiente angular e o aumento/diminuição

Em uma relação linear, à medida que o valor de $x$ aumenta (em outras palavras, à medida que você lê seu gráfico da esquerda para a direita):

-
-
-

Essas propriedades estão resumidas graficamente em .

## Encontrando o coeficiente angular por dois pontos dados

Várias vezes nesta seção calculamos um coeficiente angular desenhando um triângulo de coeficiente angular. Isso não é necessário se você já tem as coordenadas de dois pontos de uma reta. Na verdade, às vezes não é prático desenhar um triângulo de coeficiente angular. (Por exemplo, se você tem apenas informações específicas sobre dois pontos que estão próximos demais para desenhar um triângulo, ou se não consegue ver claramente coordenadas precisas onde poderia começar e terminar seu triângulo de coeficiente angular.) Aqui mostraremos como encontrar o coeficiente angular de uma reta sem desenhar um triângulo de coeficiente angular.

**Exemplo**

Seu vizinho plantou uma muda de um viveiro local no jardim da frente há vários anos. Desde então, ela vem crescendo a uma taxa constante. Ao final do terceiro ano, a árvore tinha $4{,}5\,\text{m}$ de altura. Ao final do sexto ano, a árvore tinha $8{,}1\,\text{m}$ de altura. Qual é a taxa de crescimento da árvore (o coeficiente angular)?

*Poderíamos* esboçar um gráfico para esse cenário e incluir um triângulo de coeficiente angular. Se fizéssemos isso, ficaria assim:

*Altura de uma árvore*

Pelo triângulo de coeficiente angular e temos:

$$
\begin{aligned}\text{coeficiente angular}=m& =\frac{\Delta y}{\Delta x} \\ & =\frac{3{,}6\,\text{m}}{3\,\text{anos}} \\ & =1{,}2\frac{\text{m}}{\text{ano}}\end{aligned}
$$

Então a árvore está crescendo a uma taxa de $1{,}2\,\text{m}/$

Mas espere. Nós realmente *precisávamos* dessa figura? A "elevação" de 3,6 veio de uma subtração de dois valores de $y$: $8{,}1-4{,}5$. E o "deslocamento" de 3 veio de uma subtração de dois valores de $x$: $6-3$.

Aqui está uma abordagem sem figura. Sabemos que depois de $3\,\text{anos}$, a altura é $4{,}5\,\text{m}$. Como par ordenado, essa informação nos dá o ponto $(3,4{,}5)$, que podemos rotular como $(\overset{x_1}{3},\overset{y_1}{4{,}5})$. Da mesma forma, as informações de contexto nos dizem para considerar $(6,8{,}1)$, que rotulamos como $(\overset{x_2}{6},\overset{y_2}{8{,}1})$. Aqui, $x_1$ e $y_1$ representam os valores de $x$ e $y$ do primeiro ponto, e $x_2$ e $y_2$ representam os valores de $x$ e $y$ do segundo ponto.

Agora podemos escrever uma alternativa para :

$$
 \text{coeficiente angular}=m=\frac{\Delta y}{\Delta x}=\frac{y_2-y_1}{x_2-x_1} 
$$

Isso é conhecido como *fórmula do coeficiente angular*. Os gráficos a seguir ajudam a entender por que essa fórmula funciona. Basicamente, ainda estamos usando um triângulo de coeficiente angular para calcular o coeficiente angular.

*Entendendo a fórmula do coeficiente angular*

**Aviso**

É importante usar subscrito em vez de sobrescrito na equação do coeficiente angular, porque $y^2$ significa pegar o número $y$ e elevá-lo ao quadrado. Quando usamos $y_2$, estamos dizendo que há pelo menos dois valores de $y$ na conversa, e $y_2$ é o segundo deles.

A beleza da fórmula do coeficiente angular é que, para encontrar o coeficiente angular de uma reta, não precisamos desenhar um triângulo de coeficiente angular. Vejamos um exemplo.

**Exemplo**

Uma reta passa pelos pontos $(-5,25)$ e $(4,-2)$. Encontre o coeficiente angular dessa reta.

Se você é novo nessa fórmula, pode ajudar rotular cada número antes de usar a fórmula. Os dois pontos dados são:

$$
 (\overset{x_1}{-5},\overset{y_1}{25}) \qquad (\overset{x_2}{4},\overset{y_2}{-2}) 
$$

Agora aplique a fórmula do coeficiente angular :

$$
\begin{aligned}\text{coeficiente angular}&=\frac{y_2-y_1}{x_2-x_1} \\ &=\frac{-2-25}{4-(-5)} \\ &=\frac{-27}{9} \\ &=-3\end{aligned}
$$

Observe que usamos parênteses ao substituir números negativos em $x_1$ e $y_1$. Esse é um bom hábito para se proteger de erros com subtração e sinais negativos duplos.

**Exercício**

##

**Exercício**

Você memorizou uma fórmula para encontrar o coeficiente angular entre dois pontos usando suas coordenadas?

**Exercício**

O que é uma coisa importante a fazer com o coeficiente angular para torná-lo mais significativo em um problema de aplicação?

**Exercício**

Desenhar um triângulo de coeficiente angular pode ajudar a pensar sobre o coeficiente angular. Mas o que pode acontecer que tornaria impraticável desenhar um triângulo de coeficiente angular?

##
