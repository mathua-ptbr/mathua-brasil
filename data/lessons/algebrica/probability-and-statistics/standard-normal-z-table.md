> Conteúdo adaptado de [Algebrica](https://algebrica.org/standard-normal-z-table/), CC BY-NC 4.0

## Da distribuição normal à distribuição normal padrão

Uma [distribuição normal](<../normal-distribution>) genérica \( \mathcal{N}(x; \mu, \sigma) \) sempre pode ser transformada em sua forma padronizada \( N(x; 0, 1) \) introduzindo a variável padrão \( Z \), definida como

\[Z = \frac{X - \mu}{\sigma} \]

Essa transformação, conhecida como padronização, expressa cada valor da [variável aleatória contínua](<../continuous-random-variables/>) \( X \) em termos do número de [desvios padrão](<../variance-and-covariance-of-a-random-variable/>) em que ele se afasta da [média](<../mean-or-expected-value-of-a-random-variable/>) \( \mu \). Como resultado, a nova variável \( Z \) segue uma distribuição normal padrão com média 0 e desvio padrão 1.


O processo de padronização é particularmente útil porque coloca diferentes distribuições normais em uma escala comum. Uma vez que a variável \( X \) foi transformada na variável padrão \( Z \), probabilidades e valores críticos podem ser obtidos diretamente da distribuição normal padrão \( N(x; 0, 1) \).

Isso permite que problemas estatísticos sejam resolvidos usando uma única tabela de referência universal (tabela Z), simplificando cálculos e comparações em diferentes contextos.

## Tabela Z padrão

**A tabela Z padrão** lista, para cada célula, a probabilidade acumulada à esquerda de um dado valor \(Z\). Em outras palavras, ela mostra a probabilidade de uma variável normal padrão assumir um valor menor ou igual a um escore Z especificado. Esses valores correspondem à área sob a curva normal padrão desde o infinito negativo até o ponto escolhido no eixo horizontal, representado pelo valor de \( z \).

![](/diagrams/algebrica/normal-distribution-standard-1.png)

A tabela Z completa é extensa, pois contém valores para uma ampla faixa de escores Z. Por brevidade, apenas uma parte da tabela é mostrada abaixo como um extrato ilustrativo.

z| .00| .01| .02| .03| .04| .05| .06| .07| .08| …  
---|---|---|---|---|---|---|---|---|---|---  
0,0| .5000| .5040| .5080| .5120| .5160| .5199| .5239| .5279| .5319| …  
0,1| .5398| .5438| .5478| .5517| .5557| .5596| .5636| .5675| .5714| …  
0,2| .5793| .5832| .5871| .5910| .5948| .5987| .6026| .6064| .6103| …  
0,3| .6179| .6217| .6255| .6293| .6331| .6368| .6406| .6443| .6480| …  
0,4| .6554| .6591| .6628| .6664| .6700| .6736| .6772| .6808| .6844| …  
0,5| .6915| .6950| .6985| .7019| .7054| .7088| .7123| .7157| .7190| …  
0,6| .7257| .7291| .7324| .7357| .7389| .7422| .7454| .7486| .7517| …  
0,7| .7580| .7611| .7642| .7673| .7704| .7734| .7764| .7794| .7823| …  
0,8| .7881| .7910| .7939| .7967| .7995| .8023| .8051| .8078| .8106| …  
0,9| .8159| .8186| .8212| .8238| .8264| .8289| .8315| .8340| .8365| …  
1,0| .8413| .8438| .8461| .8485| .8508| .8531| .8554| .8577| .8599| …  
…| …| …| …| …| …| …| …| …| …| …  
  
##### Diversos recursos online, tanto estáticos quanto [interativos](https://ztable.io), permitem que os usuários calculem probabilidades acumuladas para diferentes valores de \( z \).


Usar a tabela Z é simples.

  * A linha correspondente ao valor \(Z\) contém a parte [inteira](<../integers/>) e a primeira casa decimal
  * A coluna representa as casas decimais restantes a partir da segunda.
  * A célula na interseção da linha e da coluna selecionadas fornece a probabilidade acumulada até o valor especificado de \( z \).


## Exemplo 1

Vamos considerar um exemplo simples para ilustrar como a tabela Z é usada para determinar a probabilidade acumulada correspondente a um dado valor da variável padronizada \( Z \). Vamos considerar o caso de uma variável padronizada \( Z \) tal que:

\[z = 0{,}16\]

Para encontrar a probabilidade acumulada à esquerda da variável padronizada \( z \), localizamos o valor 0.1 na linha e 0.06 na coluna da tabela Z. A interseção dessas duas entradas fornece o valor de probabilidade correspondente, que neste caso é 0.5636.

z| .00| .01| .02| .03| .04| .05| **.06**| .07| .08| …  
---|---|---|---|---|---|---|---|---|---|---  
0,0| .5000| .5040| .5080| .5120| .5160| .5199| .5239| .5279| .5319| …  
**0,1**| .5398| .5438| .5478| .5517| .5557| .5596| **.5636**| .5675| .5714| …  
…| …| …| …| …| …| …| …| …| …| …  
  

Isso significa que aproximadamente 56,36% das observações em uma distribuição normal padrão ficam abaixo desse valor de \( z \). Podemos, portanto, afirmar que a probabilidade de a variável padronizada \( Z \) ser menor que \( z = 0{,}16 \) é igual a 0.5636, ou seja:

\[P(Z < 0{,}16) = 0{,}5636 \]

![](/diagrams/algebrica/normal-distribution-standard-2-1.png)

Como a área total sob a curva normal padrão é igual a 1, e a distribuição é simétrica em relação à sua [média](<../mean-or-expected-value-of-a-random-variable/>), podemos deduzir imediatamente que

\[P(Z > 0{,}16) = 1 - 0{,}5636 \]

Além disso, a probabilidade de \( Z \) estar entre 0 e 0.16 é obtida subtraindo a probabilidade acumulada até \( Z = 0 \) daquela até \( Z = 0{,}16 \):

\[P(0 < Z < 0{,}16) = P(Z < 0{,}16) - P(Z < 0) \]

Substituindo os valores correspondentes, obtemos

\[P(0 < Z < 0{,}16) = 0{,}5636 - 0{,}5 = 0{,}0636 \]

Por fim, devido à simetria da distribuição normal em relação à sua média, a probabilidade de \( Z \) estar dentro do [intervalo](<../intervals/>) \( -0{,}16 < Z < 0{,}16 \) é o dobro da probabilidade de estar entre 0 e 0.16:

\[P(-0{,}16 < Z < 0{,}16) = 2 \times P(0 < Z < 0{,}16) = 0{,}1272 \]

## Exemplo 2

Suponha que a vida útil média de uma bateria recarregável seja \( \mu = 8{,}0 \) horas, com desvio padrão de \( \sigma = 1{,}2 \) horas, e que a vida útil da bateria siga uma distribuição normal. Queremos calcular a probabilidade de uma bateria escolhida aleatoriamente durar menos de 6.5 horas.


Para encontrar a probabilidade \( P(X < 6{,}5) \), precisamos determinar a área sob a curva normal à esquerda de 6.5. Para isso, aplicamos a fórmula de padronização:

\[z = \frac{x - \mu}{\sigma} \]

onde \( x \) representa o valor observado da variável aleatória, que neste caso corresponde a 6.5 horas. Temos:

\[z = \frac{6{,}5 - 8{,}0}{1{,}2} = \frac{-1{,}5}{1{,}2} = -1{,}25 \]

Podemos então usar a tabela Z para encontrar \( P(Z < -1{,}25) \), que fornece a probabilidade acumulada associada a esse valor de \( z \).

z| .00| .01| .02| .03| .04| **.05**| .06| .07| .08| …  
---|---|---|---|---|---|---|---|---|---|---  
-1,0| .1587| .1562| .1539| .1515| .1492| .1469| .1446| .1423| .1401| …  
**-1,2**| .1151| .1131| .1112| .1093| .1075| **.1056**| .1038| .1020| .1003| …  
-1,3| .0968| .0951| .0934| .0918| .0901| .0885| .0869| .0853| .0838| …  
…| …| …| …| …| …| …| …| …| …| …  
  

Da interseção da linha e da coluna selecionadas, obtemos um valor de probabilidade igual a 0.1056. A figura abaixo ilustra onde essa probabilidade está localizada sob a curva normal padrão, correspondendo à área acumulada à esquerda de \( z = -1{,}25 \).

![](/diagrams/algebrica/normal-distribution-standard-4.png)

Da tabela normal padrão, obtemos

\[P(Z < -1{,}25) = 0{,}1056 \]

##### Isso significa que aproximadamente 10,56% de todas as baterias devem durar menos de 6.5 horas.
