> Conteúdo adaptado de [Algebrica](https://algebrica.org/root-mean-square/), CC BY-NC 4.0

## O que é a média quadrática?

A **média quadrática**, também chamada de raiz da média dos quadrados, pertence à família geral das [médias de potência](<../introduction-to-the-mean>). Ela é obtida extraindo a raiz quadrada da [média aritmética](<../arithmetic-mean>) dos valores elevados ao quadrado em um conjunto de dados. Essa medida é particularmente útil quando a direção dos dados é irrelevante, mas a magnitude de cada valor importa.

Como cada valor é elevado ao quadrado antes de ser calculada a média, os números maiores exercem uma influência mais forte sobre o resultado. Por esse motivo, a média quadrática representa efetivamente grandezas que se combinam segundo relações quadráticas, nas quais as variações de magnitude devem ser preservadas em vez de canceladas pelo sinal.

Em termos simples, ela descreve o ponto de equilíbrio da distribuição dos quadrados, fornecendo uma medida realista da intensidade média ou do valor eficaz de um conjunto de dados.


Na forma geral, a média quadrática é expressa como:

\[M_2 = \sqrt{\frac{1}{n} \sum_{i=1}^{n} x_i^2} \]

em que \(x_1, x_2, \ldots, x_n\) são os valores observados e \(n\) é o número total de elementos.

  * A média quadrática pode ser aplicada a qualquer conjunto de números reais, positivos ou negativos.
  * Como o cálculo envolve elevar cada termo ao quadrado, ela é sempre maior ou igual às médias aritmética e geométrica.
  * Ela fornece uma descrição precisa de dados que representam grandezas, como tensão, aceleração, potência ou desvio padrão, nas quais a intensidade global da variação é mais importante do que sua direção.


## Exemplo 1

Vamos considerar a variação média de temperatura em uma pequena cidade montanhosa durante cinco dias consecutivos de outono. Como as temperaturas podem oscilar acima e abaixo de zero, usaremos a média quadrática para capturar a magnitude global da variação, independentemente do sinal.

Dia| Temperatura (°C)  
---|---  
Segunda-feira| –3,5  
Terça-feira| 0,0  
Quarta-feira| 2,8  
Quinta-feira| –1,6  
Sexta-feira| 3,2  
  
Substituindo os valores observados na fórmula da média quadrática, obtemos:

\[\begin{align} M_2 &= \sqrt{\frac{(-3,5)^2 + 0,0^2 + (2,8)^2 + (-1,6)^2 + (3,2)^2}{5}} \\\\[3pt] &= \sqrt{\frac{12,25 + 0,00 + 7,84 + 2,56 + 10,24}{5}} \\\\[3pt] & = \sqrt{\frac{32,89}{5}} \approx 2,56 \end{align} \]


  * Se considerarmos a média aritmética (0,18 °C), ela é visivelmente menor que a média quadrática (2,56 °C).
  * Isso acontece porque a média aritmética leva em conta o sinal de cada valor, de modo que as temperaturas negativas compensam as positivas.
  * A média quadrática, por outro lado, mede a magnitude global das variações, fornecendo um quadro mais realista da intensidade térmica efetiva durante o período.


Portanto, a temperatura média quadrática é aproximadamente:

\[M_2 = 2,56 \text{ °C} \]

##### Esse resultado mostra que, embora a temperatura oscile acima e abaixo de zero, a média quadrática captura a intensidade global dessas variações.
