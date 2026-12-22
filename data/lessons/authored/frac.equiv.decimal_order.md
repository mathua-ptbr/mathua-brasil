# Ordenar uma lista mista de frações e decimais

Uma lista que mistura frações e decimais é ordenada convertendo cada entrada para uma única forma. Os decimais favorecem uma ordenação rápida, enquanto as frações exatas resolvem valores que parecem iguais.

## A regra

Converta cada fração em decimal dividindo, ou converta cada decimal em fração colocando-o sobre uma potência de dez. Depois compare semelhante com semelhante. Mantenha uma casa decimal a mais do que o par mais próximo precisa, porque duas entradas podem diferir por menos de um centésimo. A fração \(\frac{1}{4}\) é 0,25, então ela vem antes de 0,3.

## Um exemplo resolvido

Ordene \(\frac{3}{5}\), 0,58, \(\frac{7}{12}\) e 0,62. Dividindo, obtemos \(\frac{3}{5} = 0,6\) e \(\frac{7}{12} = 0,5833\) com quatro casas. A lista fica 0,6, 0,58, 0,5833 e 0,62. Em ordem crescente, são 0,58, depois \(\frac{7}{12}\), depois \(\frac{3}{5}\), depois 0,62. Os dois valores do meio são próximos, então a casa extra é o que os separa.

## Conferindo o resultado

Confira o par próximo de forma exata. A diferença é \(\frac{7}{12} - \frac{58}{100} = \frac{700}{1200} - \frac{696}{1200} = \frac{4}{1200}\), que é positiva, então \(\frac{7}{12}\) está de fato acima de 0,58. O valor 0,62 excede 0,6 em 0,02, então seu lugar no topo está garantido. Uma dízima periódica como 0,5833 é finita na escrita, mas não no valor, então o arredondamento não pode inverter uma comparação próxima.

Uma única forma para cada entrada é o método inteiro, e uma conferência exata protege os pares próximos.
