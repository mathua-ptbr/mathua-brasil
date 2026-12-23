> Conteúdo adaptado de [Algebrica](https://algebrica.org/harmonic-mean/), CC BY-NC 4.0

## O que é a média harmônica?

A **média harmônica** pertence à família mais ampla das [médias](<../introduction-to-the-mean/>) de potência e desempenha um papel distintivo sempre que os dados analisados se combinam de forma recíproca, e não aditiva. Em vez de somar as observações, ela toma o inverso de cada valor, calcula a média aritmética desses inversos e, em seguida, toma o inverso desse resultado.

Essa média é particularmente adequada quando se calculam médias de taxas, razões ou velocidades, como velocidade, custo por unidade ou produtividade, casos em que os valores menores exercem uma influência mais forte sobre o equilíbrio geral. Enquanto a [média aritmética](<../arithmetic-mean>) enfatiza os [números](<../types-of-numbers/>) maiores, a média harmônica destaca a contribuição dos menores, oferecendo um quadro mais preciso quando os dados variam de forma inversamente proporcional em relação a um total fixo.


Na forma geral, a média harmônica é expressa como:

\[M_{-1} = \frac{n}{\displaystyle\sum_{i=1}^{n} \frac{1}{x_i}} \]

em que \(x_1, x_2, \ldots, x_n\) são os valores positivos observados e \(n\) é o número total de elementos do conjunto de dados.

  * A média harmônica dá maior peso aos valores menores, o que a torna adequada para conjuntos de dados baseados em taxas ou quantidades proporcionais.
  * Ela só pode ser calculada para valores positivos e não nulos, pois envolve tomar o inverso de cada observação.
  * Ela é sempre menor ou igual à [média geométrica](<../geometric-mean>), que por sua vez é menor ou igual à média aritmética.
  * Quando os dados representam medidas uniformes de trabalho ou distância percorrida a velocidades variadas, a média harmônica expressa a taxa média verdadeira com mais precisão do que as outras médias.


##### A média harmônica costuma ser denotada por \( M_{-1} \) porque representa um caso específico dentro da [família das médias de Hölder](<../introduction-to-the-mean>) (ou médias de potência), correspondente ao expoente ( s = -1 ).

## Exemplo 1

Para entender como a média harmônica funciona na prática, vejamos uma situação simples envolvendo velocidade média. Imagine um carro que percorre uma estrada dividida em dois trechos iguais:

  * Na primeira metade, o carro se move a 60 km/h.
  * Na segunda metade, ele se move mais rápido, a 90 km/h.


Embora a distância seja a mesma, o tempo gasto em cada parte da viagem não é. Como a velocidade menor consome mais tempo, ela tem maior influência sobre a média geral. Por isso, usar a média aritmética \((75 \text{ km/h})\) daria um resultado enganoso; a abordagem correta é a média harmônica.

Substituindo os dois valores de velocidade na fórmula, obtemos:

\[M_{-1} = \frac{2}{\frac{1}{60} + \frac{1}{90}} = \frac{2}{\frac{5}{180}} = \frac{360}{5} = 72 \]

##### A média harmônica representa com precisão a taxa média verdadeira quando as distâncias são iguais, pois reflete o tempo adicional gasto em velocidades menores. Sua formulação captura a relação recíproca entre as variáveis, reconhecendo que o tempo varia de forma inversamente proporcional à velocidade. Em essência, a média harmônica descreve o equilíbrio dentro de dados baseados em taxas ou proporcionais, oferecendo uma medida precisa e não tendenciosa sempre que os valores cuja média se calcula representam desempenho, eficiência ou velocidade, e não quantidades diretas.

Portanto, a velocidade média harmônica da viagem é:

\[M_h = 72 \text{ km/h} \]

## Exemplo 2

Considere um cenário envolvendo uma máquina que opera a diferentes taxas de produção ao longo de cinco períodos de tempo iguais. Cada período tem a mesma duração, mas a taxa de produção, medida em unidades por minuto, varia devido a condições de eficiência ou carga de trabalho diferentes.

Período| Taxa (unidades/minuto)  
---|---  
1| 10  
2| 12  
3| 8  
4| 15  
5| 9  
  
Como cada intervalo tem a mesma duração, a maneira correta de encontrar a taxa média geral é por meio da média harmônica, e não da aritmética. Isso porque os períodos mais lentos têm um impacto mais forte sobre o resultado final, refletindo a relação inversa entre tempo e taxa.

Substituindo os valores observados, obtemos:

\[\begin{align} M_{-1} &= \frac{5}{\frac{1}{10} + \frac{1}{12} + \frac{1}{8} + \frac{1}{15} + \frac{1}{9}} \\\\[3pt] &= \frac{5}{0,1 + 0,0833 + 0,125 + 0,0667 + 0,1111} \\\\[8pt] &= \frac{5}{0,4861} \approx 10,29 \end{align} \]

Assim, a taxa média harmônica de produção é aproximadamente:

\[M_{-1} \approx 10,3 \text{ unidades por minuto} \]
