> Conteúdo adaptado de [Algebrica](https://algebrica.org/variance-and-covariance-of-a-random-variable/), CC BY-NC 4.0

## O que é a variância de uma variável aleatória?

Na estatística descritiva, a [variância](<../variance>) expressa o quanto um conjunto de valores se afasta, em média, de sua [média](<../introduction-to-the-mean>). Ela é obtida elevando ao quadrado cada desvio em relação à média e calculando a média desses quadrados, sendo geralmente expressa como:

\[\sigma^2 = \frac{1}{n}\sum_{i=1}^{n}(x_i - M)^2 \]

Uma forma equivalente destaca que a variância também pode ser obtida por meio da relação:

\[\sigma^2 = M(x^2) - [M(x)]^2 \]

Essa segunda formulação conecta a média dos valores ao quadrado com o quadrado da média, oferecendo uma maneira mais simples de calcular a dispersão quando ambas as quantidades são conhecidas.


Quando passamos para as variáveis aleatórias, o conceito de variância de uma variável aleatória \(X\) decorre naturalmente da definição geral apresentada acima, com alguns refinamentos importantes. Em termos gerais, a variância de uma variável aleatória \(X\) expressa o quanto se espera que os valores possíveis de \(X\) se afastem de sua média, isto é, de seu [valor esperado](<../mean-or-expected-value-of-a-random-variable>) \(E[X]\). Ela quantifica a dispersão global da distribuição, fornecendo uma medida de quão distantes os resultados da variável tendem a estar desse centro teórico.

No caso de [variáveis aleatórias discretas](<../discrete-random-variables>), a variância é expressa como:

\[\sigma^2 = E[(X - \mu)^2] = \sum_x (x - \mu)^2 f(x) \]

  * \(x\) representa cada valor possível que a variável aleatória \(X\) pode assumir
  * \(\mu = E[X]\) é o [valor esperado](<../mean-or-expected-value-of-a-random-variable>) ou média teórica da variável
  * \(f(x)\) é a função de probabilidade, que atribui uma probabilidade a cada resultado possível de \(X\).


No caso de [variáveis aleatórias contínuas](<../continuous-random-variables>), a variância é dada pela seguinte [integral](<../definite-integrals/>):

\[\sigma^2 = E[(X - \mu)^2] = \int_{-\infty}^{+\infty} (x - \mu)^2 f(x)\,dx \]

Aqui, \(f(x)\) é a função densidade de probabilidade, que descreve como a probabilidade está distribuída sobre os valores possíveis de \(X\).

##### Vale lembrar que, ao passar de variáveis que assumem valores discretos para aquelas definidas em um intervalo contínuo, o somatório é substituído por uma integral.

## Desvio e desvio padrão

O termo \(x - \mu\) é chamado de desvio de uma observação em relação à sua média. Ele indica quão distante um valor específico \(x\) está do ponto de referência central \(\mu = E[X]\), mostrando se esse valor está acima ou abaixo da média e em quanto.

A raiz quadrada positiva da variância, denotada por \(\sigma\), é conhecida como desvio padrão. Ela representa a quantidade típica pela qual os valores de uma variável aleatória tendem a diferir de sua média, fornecendo uma medida de dispersão mais intuitiva, expressa nas mesmas unidades dos dados.

## Exemplo 1

Consideremos uma variável aleatória \(X\) que representa o número de peças defeituosas encontradas em um lote de dez componentes produzidos por uma linha de montagem. Com base em observações anteriores, a distribuição de probabilidade de \(X\) é dada a seguir:

\(x\)| 0| 1| 2| 3| 4  
---|---|---|---|---|---  
\(f(x)\)| 0,1| 0,3| 0,4| 0,1| 0,1  
  
Vamos agora tentar calcular a variância e o desvio padrão dessa variável aleatória.


Começamos encontrando o valor esperado, que representa a média teórica da distribuição. Para uma variável aleatória discreta, o valor esperado é definido como:

\[E[X] = \sum_x x f(x) \]

Substituindo os valores numéricos, obtemos:

\[\begin{align} E[X] &= (0)(0,1) + (1)(0,3) + (2)(0,4) + (3)(0,1) + (4)(0,1) \\\\[6pt] &= 0 + 0,3 + 0,8 + 0,3 + 0,4 = 1,8 \end{align} \]

Portanto, o valor médio de \(X\) é \(\mu = 1,8\). Isso significa que, em média, espera-se cerca de 1,8 peça defeituosa em cada lote de produção.


Podemos agora calcular a variância, que, para uma variável aleatória discreta, é definida como:

\[\mathrm{Var}(X) = \sum_x (x - \mu)^2 f(x) \]

Substituindo os valores da tabela, obtemos:

\[\begin{align} \mathrm{Var}(X) &= (0 - 1,8)^2(0,1) + (1 - 1,8)^2(0,3) + (2 - 1,8)^2(0,4) + (3 - 1,8)^2(0,1) + (4 - 1,8)^2(0,1) \\\\[6pt] &= (3,24)(0,1) + (0,64)(0,3) + (0,04)(0,4) + (1,44)(0,1) + (4,84)(0,1)\\\\[6pt] &= 0,324 + 0,192 + 0,016 + 0,144 + 0,484 = 1,16 \end{align} \]

Por fim, o desvio padrão é a raiz quadrada positiva da variância:

\[\sigma = \sqrt{\mathrm{Var}(X)} = \sqrt{1,16} \approx 1,08 \]

Em conclusão, a variância de \(X\) é \( \sigma^2 = 1,16 \), e o desvio padrão é \( \sigma \approx 1,08 \).

##### Esse resultado mostra que o número de peças defeituosas por lote se desvia tipicamente cerca de uma unidade do valor médio de 1,8, indicando um nível moderado de variabilidade no processo de produção.

## Covariância de uma variável aleatória

Quando queremos examinar como duas variáveis aleatórias se relacionam, usamos a covariância. Ela quantifica em que medida duas variáveis, \(X\) e \(Y\), variam juntas. No caso de variáveis aleatórias discretas, a covariância é dada por:

\[\sigma_{XY} = E[(X - \mu_X)(Y - \mu_Y)] = \sum_x \sum_y (x - \mu_X)(y - \mu_Y) f(x, y) \]

  * \((x - \mu_X)\) representa o desvio de cada valor de \(X\) em relação à sua média.
  * \((y - \mu_Y)\) representa o desvio de cada valor de \(Y\) em relação à sua média.
  * \(f(x, y)\) denota a [distribuição de probabilidade conjunta](<../discrete-random-variables/>) das duas variáveis, que atribui uma probabilidade a cada par possível de resultados \((x, y)\).


No caso de variáveis aleatórias contínuas, a covariância é definida como:

\[\sigma_{XY} = E[(X - \mu_X)(Y - \mu_Y)] = \int_{-\infty}^{+\infty} \int_{-\infty}^{+\infty} (x - \mu_X)(y - \mu_Y) f(x, y), dx, dy \]

Nessa expressão, \(f(x, y)\) denota a [função densidade de probabilidade conjunta](<../continuous-random-variables>) das duas variáveis.

## Coeficiente de correlação

Para entender quão fortemente duas variáveis aleatórias \(X\) e \(Y\) estão linearmente relacionadas, usamos uma medida conhecida como coeficiente de correlação. Diferentemente da covariância, que apenas indica se duas grandezas se movem no mesmo sentido ou em sentidos opostos, o coeficiente de correlação fornece uma medida padronizada, independente da escala das variáveis.

Ele é obtido dividindo a covariância pelo produto dos desvios padrão de \(X\) e \(Y\). Essa etapa de normalização remove a influência das unidades de medida e permite que a relação entre as duas variáveis seja expressa em uma escala numérica fixa.

Formalmente, o coeficiente de correlação, denotado por \(\rho_{XY}\), é definido como:

\[\rho_{XY} = \frac{\sigma_{XY}}{\sigma_X \sigma_Y} = \frac{\mathrm{Cov}(X, Y)}{\sqrt{\mathrm{Var}(X)} \sqrt{\mathrm{Var}(Y)}} \]

  * \(\sigma_{XY}\) representa a covariância entre \(X\) e \(Y\)
  * \(\sigma_X\), \(\sigma_Y\) são os respectivos desvios padrão das duas variáveis.
  * O valor de \(\rho_{XY}\) está sempre entre \(−1\) e \(+1\).


Um valor próximo de 1 indica uma forte relação linear positiva, e ambas as variáveis tendem a aumentar juntas. Um valor próximo de \(−1\) indica uma forte relação negativa, de modo que, quando uma variável aumenta, a outra tende a diminuir. Um valor próximo de 0 sugere que não há associação linear entre elas.

## Exemplo 2

Consideremos uma situação em que duas variáveis aleatórias estão fortemente relacionadas, mas não de forma perfeita. A variável \(X\) pode representar o número de horas dedicadas ao estudo durante uma semana, e \(Y\) o resultado correspondente obtido em uma breve avaliação. A distribuição de probabilidade conjunta delas é definida a seguir:

\(X\)| \(Y\)| \(f(x, y)\)  
---|---|---  
1| 2| 0,2  
2| 3| 0,3  
3| 5| 0,3  
4| 6| 0,2  
  
Vamos calcular o coeficiente de correlação.

##### A tabela mostra uma clara relação positiva: valores maiores de \(X\) estão geralmente associados a valores maiores de \(Y\), embora não de forma perfeitamente proporcional.


Começamos calculando os valores esperados das duas variáveis, que são obtidos da seguinte forma:

\[\begin{align} E[X] &= (1)(0,2) + (2)(0,3) + (3)(0,3) + (4)(0,2) = 2,5 \\\\[6pt] E[Y] &= (2)(0,2) + (3)(0,3) + (5)(0,3) + (6)(0,2)\ = 4,0 \end{align} \]

O valor esperado do produto \(XY\) é: \[\begin{align} E[XY] &= (1 \cdot 2)(0,2) + (2 \cdot 3)(0,3) + (3 \cdot 5)(0,3) + (4 \cdot 6)(0,2) \\\\[6pt] &= 0,4 + 1,8 + 4,5 + 4,8 = 11,5 \end{align} \]


Podemos agora calcular a covariância:

\[\begin{align} \mathrm{Cov}(X, Y) &= E[XY] - E[X]E[Y] \\\\[6pt] &= 11,5 - (2,5)(4,0) = 11,5 - 10 = 1,5 \end{align} \]


A variância de \(X\) é: \[\mathrm{Var}(X) = E[X^2] - [E[X]]^2 = 7,3 - (2,5)^2 = 7,3 - 6,25 = 1,05 \]

A variância de \(Y\) é: \[\mathrm{Var}(Y) = E[Y^2] - [E[Y]]^2 = 18,2 - (4,0)^2 = 18,2 - 16 = 2,2 \]


O coeficiente de correlação é obtido como: \[\begin{align} \rho_{XY} &= \frac{\mathrm{Cov}(X, Y)}{\sqrt{\mathrm{Var}(X)} \sqrt{\mathrm{Var}(Y)}} \\\\[6pt] &= \frac{1,5}{\sqrt{1,05}\sqrt{2,2}} \\\\[6pt] &= \frac{1,5}{1,075 \times 1,483} = \frac{1,5}{1,594} \approx 0,94 \end{align} \]

A correlação entre \(X\) e \(Y\) é aproximadamente 0,94. Esse valor indica uma relação linear positiva muito forte: quando \(X\) aumenta, \(Y\) tende a aumentar quase proporcionalmente, embora não de forma perfeitamente exata.
