> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Noções Básicas de Funções

Nesta seção, apresentaremos um tópico que será essencial para o aprendizado matemático contínuo: as funções. As funções devem ser pensadas como máquinas que transformam um número em outro número, de modo muito semelhante a como uma caixa registradora pode transformar uma quantidade de quilogramas de frutas em um preço.

## Definição Informal de uma Função

Estamos familiarizados com o símbolo $\sqrt{\phantom{x}}$. Esse símbolo é usado para transformar números em suas raízes quadradas. Às vezes é simples fazer isso no papel ou de cabeça, e às vezes ajuda ter uma calculadora. Podemos ver alguns cálculos na Figura .

*Valores de $\sqrt{x}$*

O símbolo $\sqrt{\phantom{x}}$ representa um *processo*; é uma forma de transformar números em outros números. Essa ideia de ter um processo para transformar números em outros números é o tópico fundamental deste capítulo.

**Definição**

Função (Definição Informal)

Uma *função* é um processo para transformar números em números (potencialmente) diferentes. O processo deve ser *consistente*, no sentido de que, sempre que você o aplica a um determinado número, você sempre obtém o mesmo resultado.

A Seção  aborda uma definição mais técnica para funções e cobre tópicos que são mais apropriados ao usar essa definição. A Definição  é tão ampla que você provavelmente usa funções o tempo todo.

**Exemplo**

Em cada um destes exemplos, algum processo é usado para transformar um número em outro.

- Se você converte o ano de nascimento de uma pessoa em sua idade, você está usando uma função.
- Se você consulta o valor Kelly Blue Book de um Honda Odyssey com base em sua idade, você está usando uma função.
- Se você usa a quantidade esperada de convidados de uma festa para determinar quantas pizzas deve encomendar, você está usando uma função.

A função $\sqrt{\phantom{x}}$ é consistente; por exemplo, toda vez que você calcula $\sqrt{9}$, você sempre obtém 3. Um fato interessante é que $\sqrt{\phantom{x}}$ não é encontrado na maioria dos teclados e, ainda assim, os computadores conseguem calcular raízes quadradas. Os técnicos de informática escrevem $\operatorname{sqrt}(\phantom{x})$ quando querem calcular uma raiz quadrada, como vemos na Figura .

*Valores de $\operatorname{sqrt}(x)$*

Os parênteses em $\operatorname{sqrt}\highlight{(\phantom{x})}$ são muito importantes. Para ver por quê, tente se colocar na "mente" de um computador. O computador reconhecerá `sqrt` e saberá que precisa calcular uma raiz quadrada, mas sem os parênteses ele pensará que precisa calcular `sqrt4` e depois colocar um `9` no final, o que produziria um resultado final de 29. Provavelmente não era isso que se pretendia. E assim o propósito dos parênteses em `sqrt(49)` é ser deliberadamente claro.

As funções têm seus próprios nomes. Vimos uma função chamada $\operatorname{sqrt}$, mas qualquer nome que você possa imaginar é permitido. Nas ciências, é comum nomear funções com palavras inteiras, como $\operatorname{weight}$ ou $\operatorname{health\_index}$. Em matemática, frequentemente abreviamos esses nomes de funções para $w$ ou $h$. E, é claro, como a própria palavra "função" começa com "f", muitas vezes nomearemos uma função como $f$.

**Aviso**

Ambiguidade de Notação

Em alguns contextos, o símbolo $t$ pode representar uma variável (um número representado por uma letra) e, em outros contextos, $t$ pode representar uma função (um processo para transformar números em outros números). Mantendo-nos conscientes do *contexto* de uma investigação, evitamos confusão.

Em seguida, precisamos discutir como usamos o nome de uma função.

**Definição**

Notação de Função

A notação padrão para se referir a funções envolve dar à própria função um nome e, em seguida, escrever:

$$
 \begin{matrix} \text{nome}\\ \text{da}\\ \text{função} \end{matrix} \left( \begin{matrix} \\ \text{entrada}\\ \\ \end{matrix} \right) 
$$

**Exemplo**

$f(13)$ é pronunciado "f de 13". A palavra "de" é muito importante, porque nos lembra que $f$ é um processo e que estamos prestes a aplicar esse processo ao valor de entrada 13. Então $f$ é a função, 13 é a entrada, e $f(13)$ é a saída que obteríamos ao usar 13 como entrada.

$f(x)$ é pronunciado "f de x". Isso é exatamente como o exemplo anterior, exceto que a entrada não é nenhum número específico. O valor de $x$ poderia ser 13 ou qualquer outro número. Qualquer que seja o valor de $x$, $f(x)$ significa a saída correspondente da função $f$.

$\operatorname{BudgetDeficit}(2017)$ é pronunciado "BudgetDeficit de 2017". Isso provavelmente se refere a uma função que toma um ano como entrada e dá como saída o déficit orçamentário federal daquele ano. O processo aqui de transformar um ano em um valor em dólares pode não envolver nenhuma fórmula matemática, mas sim consultar informações no site do Congressional Budget Office.

**Observação**

Embora uma função tenha um nome como $f$, e a entrada dessa função frequentemente tenha um nome de variável como $x$, a expressão $f(x)$ representa a saída da função. Para deixar claro, $f(x)$ *não* é uma função. Em vez disso, $f$ é uma função, e $f(x)$ é sua saída quando o número $x$ foi usado como entrada.

**Exercício**

Nos exemplos a seguir, uma função é dada por meio de uma fórmula, e vamos calcular o valor da função em valores específicos. Veja a Seção  para uma revisão sobre como calcular o valor de expressões.

**Exemplo**

Seja $V$ a função definida por $V(t)=-5t+1$.

1.
2.
3.

1)
2)
3)

**Exemplo**

Seja $L$ a função definida por $L(z)=2z^2-z+3$.

1.
2.
3.

1)
2)
3)

**Exercício**

**Exercício**

**Aviso**

Mais Ambiguidade de Notação

Como mencionado no Aviso , precisamos permanecer conscientes do contexto de qualquer símbolo que estejamos usando. Considere a expressão $a(b)$. Isso poderia facilmente significar a saída de uma função $a$ com entrada $b$. Também poderia significar que dois números $a$ e $b$ precisam ser multiplicados. Tudo depende do contexto em que esses símbolos estão sendo usados.

Às vezes é útil pensar em uma função como uma máquina, como na Figura . Uma *função* tem a capacidade de receber todos os tipos de números diferentes em seu funil (bandeja de alimentação) como entradas e transformá-los em suas saídas.
## Tabelas e Gráficos

Como as funções são potencialmente complicadas, queremos maneiras de entendê-las mais facilmente. Duas ferramentas básicas para entender melhor uma função são as tabelas e os gráficos.

**Exemplo**

Uma Tabela para a Função Déficit Orçamentário

Considere a função $\operatorname{BudgetDeficit}$, que toma um ano como entrada e dá como saída o déficit orçamentário federal dos EUA para aquele ano. Por exemplo, o site do Congressional Budget Office nos diz que $\operatorname{BudgetDeficit}(2009)$ é $$\$1,41$$ trilhão. Se quisermos entender melhor essa função, podemos fazer uma tabela de todas as entradas e saídas que conseguirmos encontrar. Usando o site do CBO (), podemos montar a Tabela .

Como essa tabela é útil? Há coisas sobre a função que agora podemos ver ao observar os números nessa tabela.

- Podemos ver que o déficit orçamentário teve um pico entre 2008 e 2009.
- E caiu novamente entre 2012 e 2013.
- Parece permanecer aproximadamente estável por vários anos seguidos, com saltos ou quedas grandes ocasionais.

Essas observações nos ajudam a entender um pouco melhor a função $\operatorname{BudgetDeficit}$.

**Exercício**

**Exemplo**

Uma Tabela para a Função Raiz Quadrada

Voltemos ao nosso exemplo da função $\operatorname{sqrt}$. Tabulando algumas entradas e saídas, obtemos a Figura .

Como essa tabela é útil? Aqui estão algumas observações que podemos fazer agora.

- Podemos ver que, quando os números de entrada aumentam, os números de saída também aumentam.
- Podemos ver que, embora as saídas estejam aumentando, elas aumentam cada vez menos a cada passo à frente em $x$.

Essas observações nos ajudam a entender um pouco melhor $\operatorname{sqrt}$. Por exemplo, com base nessas observações, qual você acha que é maior: a diferença entre $\operatorname{sqrt}(23)$ e $\operatorname{sqrt}(24)$, ou a diferença entre $\operatorname{sqrt}(85)$ e $\operatorname{sqrt}(86)$?

**Exercício**

Outra ferramenta poderosa para entender melhor uma função é um gráfico. Dada uma função $f$, uma maneira de fazer seu gráfico é tomar uma tabela de valores de entrada e saída e ler cada linha como as coordenadas de um ponto no plano $xy$.

**Exemplo**

Um Gráfico para a Função Déficit Orçamentário

Voltando à função $\operatorname{BudgetDeficit}$ que estudamos no Exemplo , para fazer um gráfico dessa função, vemos a Tabela  como uma lista de pontos com coordenadas $x$ e $y$, como na Figura . Em seguida, marcamos esses pontos em um conjunto de eixos coordenados, como na Figura . Os pontos foram conectados com uma curva para que possamos ver o padrão geral dado pela progressão dos pontos. Como não havia nenhum dado real para entradas entre dois anos quaisquer, a curva é tracejada. Ou seja, essa curva é tracejada porque representa apenas o melhor palpite de alguém sobre como conectar os pontos marcados. Apenas os pontos marcados em si são precisos.

Como esse gráfico nos ajudou a entender melhor a função? Todas as observações que fizemos no Exemplo  são talvez ainda mais claras agora. Por exemplo, o pico no déficit entre 2008 e 2009 agora é visualmente aparente. Buscando uma explicação para esse pico, lembramos que houve uma crise financeira no final de 2008. A receita proveniente dos impostos de renda caiu ao mesmo tempo em que dinheiro federal foi gasto para evitar perdas maiores.

**Exemplo**

Um Gráfico para a Função Raiz Quadrada

Vamos agora construir um gráfico para $\operatorname{sqrt}$. Tabulando entradas e saídas, obtemos os pontos na Figura , que por sua vez nos dá o gráfico na Figura .

Assim como no exemplo anterior, marcamos pontos onde temos coordenadas concretas e, em seguida, fizemos nossa melhor tentativa de conectar esses pontos com uma curva. Diferentemente do exemplo anterior, aqui acreditamos que os pontos continuarão seguindo o mesmo padrão indefinidamente para a direita e, por isso, adicionamos uma seta ao gráfico.

O que esse gráfico fez para melhorar nossa compreensão de $\operatorname{sqrt}$? À medida que as entradas (valores de $x$) aumentam, as saídas (valores de $y$) também aumentam, embora não na mesma taxa. De fato, podemos ver que nosso gráfico é íngreme à esquerda e menos íngreme à medida que avançamos para a direita. Isso confirma nossa observação anterior no Exemplo  de que as saídas aumentam em quantidades cada vez menores à medida que a entrada aumenta.

**Observação**

Gráfico de uma Função

Dada uma função $f$, quando nos referimos a um *gráfico de $f$*, *não* estamos nos referindo a uma imagem inteira, como a Figura . Um gráfico de $f$ é apenas *parte* dessa imagem — a curva e os pontos que ela conecta. Todo o resto (eixos, marcas de escala, a grade, rótulos e o espaço em branco ao redor) é apenas decoração útil para que possamos ler o gráfico mais facilmente.

**Observação**

Um Mal-entendido Comum de Redação

É comum referir-se ao gráfico de $f$ como o *gráfico da equação $y=f(x)$*. No entanto, devemos evitar dizer "o gráfico de $f(x)$". Isso indicaria um mal-entendido da nossa notação. Pois $f(x)$ é a saída para uma certa entrada $x$. Isso significa que $f(x)$ é apenas um número e não merece uma imagem bidimensional.

Embora seja importante saber fazer o gráfico de uma função $f$, também precisamos ser capazes de olhar para um gráfico e lê-lo bem. Um gráfico de $f$ nos fornece informações específicas úteis sobre $f$; ele nos diz o que $f$ faz com seus valores de entrada. Quando estávamos fazendo gráficos, marcamos pontos da forma

$$
 (\text{entrada},\text{saída}) 
$$

Agora, dado um gráfico de $f$, interpretamos as coordenadas da mesma maneira.

**Exemplo**

Na Figura  temos o gráfico de uma função $f$. Se quisermos encontrar $f(1)$, reconhecemos que 1 está sendo usado como entrada. Então queremos encontrar um ponto da forma $(1,\phantom{y})$. Procurando a coordenada $x$ igual a 1 na Figura , encontramos que o único ponto desse tipo é $(1,2)$. Portanto, a saída para 1 é 2; em outras palavras, $f(1)=2$.

**Exercício**

**Exemplo**

Taxas de Desemprego

Suponha que $u$ seja a função desemprego do tempo. Ou seja, $u(t)$ é a taxa de desemprego nos Estados Unidos no ano $t$. O gráfico da equação $y=u(t)$ é dado na Figura  ().

*Desemprego nos Estados Unidos*

Qual era o desemprego em 2008? É uma questão simples usar a Figura  para descobrir que o desemprego era de quase $6\%$ em 2008. Fazer essa pergunta é exatamente a mesma coisa que pedir para encontrar $u(2008)$. Ou seja, temos uma pergunta que pode ser feita tanto de uma forma cotidiana em português quanto de uma forma mais concisa, carregada de notação matemática:

"Qual era o desemprego em 2008?"

"Encontre $u(2008)$."

Se usarmos a tabela para estabelecer que $u(2009)\approx9,25$, então devemos estar preparados para traduzir isso para o português cotidiano usando o contexto da função: Em 2009, o desemprego nos  era de cerca de $9,25\%$.

Se fizermos a pergunta "quando o desemprego estava em $5\%$", podemos ler o gráfico e ver que houve dois momentos assim: meados de 2007 e cerca de 2016. Mas há novamente uma forma mais carregada de notação matemática de fazer essa pergunta. Ou seja, como nos é dito que a saída de $u$ é 5, estamos sendo solicitados a resolver a equação $u(t)=5$. Então o seguinte comunica a mesma coisa:

"Quando o desemprego estava em $5\%$?"

"Resolva a equação $u(t)=5$."

E nossa resposta a essa pergunta é:

"O desemprego estava em $5\%$ em meados de 2007 e cerca de 2016."

"$t\approx2007,5$ ou $t\approx2016$."

**Exercício**

## Traduzindo Entre Quatro Descrições da Mesma Função

Observamos que as funções são complicadas e queremos maneiras de torná-las mais fáceis de entender. É comum encontrar um problema envolvendo uma função e não saber como encontrar uma solução para esse problema. A maioria das funções tem pelo menos quatro maneiras padrão de pensarmos sobre elas e, se aprendermos a traduzir entre essas quatro perspectivas, frequentemente descobrimos que uma delas torna um dado problema mais fácil de resolver.

Os quatro modos de trabalhar com uma dada função são

- uma descrição verbal
- uma tabela de entradas e saídas
- um gráfico da função
- uma fórmula para a função

Isso foi visualizado na Figura .

*Perspectivas de uma Função*

**Exemplo**

Considere uma função $f$ que eleva sua entrada ao quadrado e depois adiciona 1. Traduza essa descrição verbal de $f$ em uma tabela, um gráfico e uma fórmula.

Para fazer uma tabela para $f$, teremos que selecionar alguns valores de entrada $x$. Essas escolhas são inteiramente nossas, então podemos escolher valores pequenos e fáceis de trabalhar. No entanto, não devemos evitar valores de entrada negativos. Dada a descrição verbal, devemos ser capazes de calcular uma coluna de valores de saída. A Figura  é uma tabela possível que poderíamos obter.

Uma vez que temos uma tabela para $f$, podemos fazer um gráfico para $f$ como na Figura , usando a tabela para marcar pontos.

Por fim, devemos encontrar uma fórmula para $f$. Isso significa que precisamos escrever uma expressão algébrica que diga a mesma coisa sobre $f$ que a descrição verbal, a tabela e o gráfico. Para este exemplo, podemos nos concentrar na descrição verbal. Como $f$ toma sua entrada, eleva ao quadrado e adiciona 1, temos que

$$
 f(x)=x^2+1 
$$

.

**Exemplo**

Seja $F$ a função que toma uma temperatura em Celsius como entrada e dá como saída a temperatura correspondente em Fahrenheit. Traduza essa descrição verbal de $F$ em uma tabela, um gráfico e uma fórmula.

Para fazer uma tabela para $F$, precisaremos nos basear no que sabemos sobre temperaturas em Celsius e Fahrenheit. É um fato que a temperatura de congelamento da água ao nível do mar é $0\,\text{celsius}$, que equivale a $32\,\text{fahrenheit}$. Além disso, a temperatura de ebulição da água ao nível do mar é $100\,\text{celsius}$, que é o mesmo que $212\,\text{fahrenheit}$. Mais uma informação que podemos ter é que a temperatura corporal humana padrão é $37\,\text{celsius}$, ou $98,6\,\text{fahrenheit}$. Tudo isso está compilado na Figura . Observe que tabulamos entradas e saídas trabalhando com o contexto da função, não com qualquer cálculo.

Uma vez estabelecida uma tabela, fazer um gráfico marcando pontos é uma questão simples, como na Figura . Os três pontos marcados parecem estar em uma linha reta, então achamos razoável conectá-los dessa maneira.

Para encontrar uma fórmula para $F$, a definição verbal não ajuda muito diretamente. Mas o gráfico de $F$ parece ser uma linha reta. E equações lineares nos são familiares. Essa reta tem uma interseção com o eixo $y$ em $(0,32)$ e um coeficiente angular que podemos calcular: $\frac{212-32}{100-0}=\frac{180}{100}=\frac{9}{5}$. Então a equação dessa reta é $y=\frac{9}{5}C+32$. Por outro lado, a equação desse gráfico é $y=F(C)$, já que é um gráfico da função $F$. Então, evidentemente,

$$
 F(C)=\frac{9}{5}C+32 
$$

.

##

**Exercício**

Quando $g$ é uma função, como você deve dizer em voz alta "$g(x)$?"

**Exercício**

Há quatro maneiras principais de comunicar como uma função transforma suas entradas em suas saídas. Quais são elas?

**Exercício**

Qual é geralmente uma maneira aceitável de digitar "a raiz quadrada de $x$" se você tiver que digitá-la usando um teclado comum?

##

**Exercício**

**Exercício**

**Exercício**

**Exercício**
