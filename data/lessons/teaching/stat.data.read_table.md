> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Explorando dados com duas variáveis e taxa de variação

Esta seção trata de fazer observações sobre dados e os padrões que você pode ver. Em alguns casos, conseguimos transformar essas observações em cálculos matemáticos úteis.

## Modelando dados com duas variáveis

A matemática nos ajuda a entender dados do mundo ao nosso redor. Podemos usar o que descobrimos para compreender melhor o mundo e tomar decisões melhores. Aqui está um exemplo com dados econômicos dos EUA, representados em um plano cartesiano.

Para os anos de 2000 a 2021, considere qual porcentagem da riqueza americana era detida pelo 1% mais rico dos americanos. A tabela abaixo apresenta os números (fonte: [FEE.org](https://fee.org/articles/the-top-1-hold-a-record-amount-of-wealth-in-the-us-here-s-how-much-and-why/)), mas qualquer padrão ali pode não ser aparente ao olhar os dados organizados dessa forma. Representar os dados em um sistema de coordenadas cartesianas pode tornar visível um padrão ou tendência geral.

| ano | % | ano | % |
|---:|---:|---:|---:|
| 2000 | 28,5 | 2011 | 29,4 |
| 2001 | 27,0 | 2012 | 29,5 |
| 2002 | 26,0 | 2013 | 30,2 |
| 2003 | 25,0 | 2014 | 30,5 |
| 2004 | 27,3 | 2015 | 31,1 |
| 2005 | 27,7 | 2016 | 31,2 |
| 2006 | 28,7 | 2017 | 31,0 |
| 2007 | 29,0 | 2018 | 31,0 |
| 2008 | 29,1 | 2019 | 30,9 |
| 2009 | 27,0 | 2020 | 30,2 |
| 2010 | 28,4 | 2021 | 32,1 |

*Tabela: Participação de toda a renda detida pelo 1% mais rico dos assalariados, 2000 a 2021*

![Um gráfico de dispersão da porcentagem da riqueza dos Estados Unidos detida pelo 1% mais rico em cada ano de 2000 a 2021.](/diagrams/statistics/top-one-percent-wealth-scatter.svg)
*Participação de toda a renda detida pelo 1% mais rico dos assalariados*

Que observações você vê agora que não conseguia ver facilmente nos números da tabela? Você vê evidências da pandemia de COVID? Evidências da Grande Recessão de 2008?

De modo geral, você vê um padrão maior na distribuição de riqueza? Supondo que você veja o padrão de crescimento, é mais fácil percebê-lo no gráfico do que na tabela?

## Padrões em tabelas

**Exemplo**

Encontre um padrão em cada tabela, usando apenas a própria tabela. Qual é a entrada que falta em cada tabela? Você consegue descrever cada padrão em palavras e/ou em linguagem matemática?

*Padrões em 3 tabelas*



*Padrões em 3 tabelas*

Em geral, em uma tabela com duas colunas de dados, podemos pensar na tabela como *atribuindo* um valor à direita para cada valor à esquerda. A primeira tabela *atribui* "branco" a "preto", como seu oposto. A segunda tabela *atribui* "Paris" a "França", como sua capital. A terceira tabela *atribui* 10 a 5, como seu dobro.
Apenas a terceira tabela do exemplo é uma tabela de números. Vamos examinar esses dados graficamente.
Com os dados representados, e a pergunta sendo o que deve acontecer quando $x$ é 5, nossos olhos podem convergir para o ponto $(5,10)$ e concluímos que o valor que falta será 10. Graficamente, não precisamos usar a observação de que os valores de $y$ eram o dobro dos valores de $x$.

Para cada uma das tabelas a seguir, encontre uma equação que descreva o padrão que você vê. O reconhecimento de padrões numéricos pode ou não vir naturalmente para você, e talvez você queira usar um gráfico para ajudar a processar visualmente os números. De qualquer forma, o reconhecimento de padrões é uma habilidade matemática importante que qualquer pessoa pode desenvolver. As soluções desses exercícios oferecem algumas dicas sobre quais padrões você pode procurar.

**Exercício**

**Exercício**

**Exercício**

## Taxa de variação

Para um trabalhador que recebe por hora, a quantia de dinheiro que ele ganha depende de quantas horas ele trabalha. Se um trabalhador ganha $$\$15$$ por hora, então 10 horas de trabalho correspondem a $$\$150$$ de pagamento. Trabalhar *uma* hora adicional mudará 10 horas para 11 horas; e isso fará com que os $$\$150$$ de pagamento subam *quinze* dólares, para $$\$165$$ de pagamento. Sempre que comparamos como uma quantia muda (dólares ganhos) como consequência de outra quantia mudar (horas trabalhadas), estamos falando de uma *taxa de variação*.

Dada uma tabela de dados com duas variáveis, entre quaisquer duas linhas podemos calcular uma *taxa de variação*.

**Exemplo**

Os dados a seguir, apresentados tanto em forma de tabela quanto em forma de gráfico, fornecem as contagens de diagnósticos de câncer invasivo no Oregon ao longo de um período. ()

Observe que a queda acentuada em 2020 provavelmente se explica pelo subdiagnóstico, quando as pessoas estavam em quarentena em casa e era difícil consultar um médico para coisas como um exame de rastreamento de câncer.

Qual foi a *taxa de variação* nos diagnósticos de câncer invasivo no Oregon entre 2000 e 2010? A variação total (líquida) nos diagnósticos nesse intervalo de tempo é

$$
 19887 - 17458 = 2429 
$$

o que significa que houve 2429 casos a mais de câncer invasivo em 2010 do que em 2000. Como se passaram 10 anos (o que você pode calcular como $2010-2000$), a taxa de variação é de 2429 diagnósticos por 10 anos, ou

$$
 \frac{2429\,\text{diagnósticos}}{10\,\text{anos}}=242,9\,\frac{\text{diagnósticos}}{\text{ano}} 
$$

Lemos essa última quantidade como "242,9 diagnósticos por ano". Essa taxa de variação significa que, entre os anos 2000 e 2010, houve 242,9 diagnósticos a mais *a cada* ano, em média. Isso é apenas uma média ao longo desses dez anos — não significa que os diagnósticos cresceram exatamente nessa quantidade a cada ano.

**Exercício**

Use os dados do exemplo para encontrar a taxa de variação nos diagnósticos de câncer invasivo no Oregon entre 2000 e 2003.

Solução

E qual foi a taxa de variação entre 2015 e 2020?

Solução

Estamos prontos para dar uma definição formal de "taxa de variação". Considerando nosso trabalho do exemplo e do exercício, estabelecemos:

**Definição**

Taxa de variação

Se $\left(x_1,y_1\right)$ e $\left(x_2,y_2\right)$ são dois pontos de dados de um conjunto de dados com duas variáveis, então a *taxa de variação* entre eles é

$$
 \frac{\text{variação em y}}{\text{variação em x}}=\frac{\Delta y}{\Delta x}=\frac{y_2-y_1}{x_2-x_1} 
$$

. A letra grega delta, $\Delta$, é usada para representar "variação em", pois é a primeira letra da palavra grega para "diferença".

No exemplo e no exercício, encontramos três taxas de variação. A figura destaca os três pares de pontos que foram usados para fazer esses cálculos.

Observe como, quanto maior a taxa de variação numérica entre dois pontos, mais inclinada é a reta que os conecta. Além disso, quando os valores de $y$ diminuíam ao ler o gráfico da esquerda para a direita, a taxa de variação era negativa. Essa observação é tão importante que vamos colocá-la em uma observação oficial.

**Observação**

A taxa de variação entre dois pontos de dados está relacionada à inclinação do segmento de reta que conecta esses pontos.

1. Quanto mais inclinada a reta, maior a taxa de variação, e vice-versa.
2. Se uma taxa de variação entre dois pontos de dados for igual a outra taxa de variação entre dois pontos de dados diferentes, então os segmentos de reta correspondentes terão a mesma inclinação.
3. Sempre medimos a taxa de variação da esquerda para a direita. Quando um segmento de reta entre dois pontos de dados sobe da esquerda para a direita, a taxa de variação entre esses pontos será positiva. Quando um segmento de reta entre dois pontos de dados desce da esquerda para a direita, a taxa de variação entre esses pontos será negativa.

Na solução do exercício, a observação-chave foi que a taxa de variação de uma linha para a seguinte era constante: 3 unidades de aumento em $y$ para cada 1 unidade de aumento em $x$. Representando esse padrão graficamente na figura, vemos que cada segmento de reta aqui tem a mesma inclinação, então o quadro todo é uma reta.

Sempre que a taxa de variação for constante, não importando qual par de $(x,y)$ (ou par de dados) seja escolhido de um conjunto de dados, então você pode concluir que o gráfico será uma reta *mesmo sem fazer o gráfico*. Chamamos esse tipo de relação de relação *linear*. Estudaremos as relações lineares com mais detalhes ao longo deste capítulo. Agora, nesta seção, consideramos importante simplesmente identificar se os dados têm ou não uma relação linear.

**Exercício**

**Exercício**

**Exercício**

Vamos voltar aos dados com que abrimos a seção, na figura. Esses dados são lineares? Bem, sim e não. Para ser completamente honesto, não são lineares. É fácil identificar pares de pontos em que a inclinação muda de um par para o seguinte. Em outras palavras, os pontos não se alinham em uma única reta.

No entanto, se recuarmos um pouco, parece haver uma tendência geral de crescimento que é capturada pela reta sobreposta aos dados na figura. Os pontos sobre a reta sobreposta *têm* um padrão linear. Vamos estimar a taxa de variação entre algum par de pontos dessa reta. Somos livres para usar qualquer par de pontos para fazer isso, então vamos facilitar esse cálculo escolhendo pontos que podemos identificar claramente no gráfico: $(2005,27,7)$ e $(2018,31)$.

![Um gráfico de dispersão da porcentagem da riqueza dos Estados Unidos detida pelo 1% mais rico de 2000 a 2021, com uma reta de tendência sobreposta e os pontos (2005, 27,7) e (2018, 31) marcados.](/diagrams/statistics/top-one-percent-wealth-trend.svg)
*Participação de toda a renda detida pelo 1% mais rico, Estados Unidos, 2000–2021*

A taxa de variação entre esses dois pontos é

$$
 \frac{(31-27,7)\,\text{pontos pct.}}{(2018-2005)\,\text{anos}}=\frac{3,4\,\text{pontos pct.}}{13\,\text{anos}}\approx0,2615\,\frac{\text{pontos pct.}}{\text{ano}} 
$$

Assim, podemos dizer que, *em média*, a taxa de variação expressa por esses dados é de 0,2615 pontos percentuais por ano.

##

**Exercício**

Dada uma tabela de dados com valores de $x$ e $y$, explique como calcular a taxa de variação de uma linha para a seguinte.

**Exercício**

Se há uma tabela de dados com valores de $x$ e $y$, e o gráfico de todos esses dados forma uma reta, o que é verdade sobre as taxas de variação à medida que você passa de uma linha para outra na tabela?

**Exercício**

O que significa uma taxa de variação ser positiva em comparação com negativa?

##
