# Distância de Cook

A distância de Cook mede o quanto os valores ajustados de uma regressão mudam quando uma observação é removida, de modo que ela ordena as observações por influência.

## Influência de um ponto

Uma observação é influente quando removê-la desloca a reta ajustada de forma perceptível, o que não é o mesmo que ser um valor atípico. Um ponto com resíduo grande, mas pouco alavancamento, não desloca nada, enquanto um ponto com resíduo modesto na borda do intervalo do preditor pode deslocar tudo. A distância de Cook combina os dois, ponderando o resíduo pelo alavancamento \(h_i\) por meio de \(D_i = r_i^2 h_i/(p(1-h_i)^2)\), com p o número de parâmetros.

## O ponto de corte 4/n

Uma regra comum sinaliza observações com \(D_i\) acima de \(4/n\). Para 50 observações, o limiar é \(4/50 = 0,08\), um número pequeno, fácil de ultrapassar, e que serve para motivar uma inspeção, não uma exclusão. O limiar é um instrumento de triagem, e não um teste, de modo que não diz nada sobre se a observação está errada.

## Uma verificação resolvida

Com 40 observações, o ponto de corte é \(4/40 = 0,1\). Suponha que um ponto tenha alavancamento 0,2, um resíduo padronizado de 2 e que o modelo tenha 2 parâmetros. Então \(D = 4 \times 0,2/(2 \times 0,64) = 0,8/1,28 = 0,625\), mais de seis vezes o ponto de corte, de modo que vale a pena examinar o ponto. Removê-lo e reajustar o modelo mostra a mudança no coeficiente angular, que é o número de que o leitor precisa.

Uma distância grande é uma pergunta sobre os dados, e não um veredito, de modo que a resposta pertence ao relatório, ao lado do modelo ajustado.
