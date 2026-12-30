# Medida exterior

A medida exterior atribui um tamanho a todo subconjunto da reta ao cobri-lo com intervalos. É o primeiro passo da construção de Lebesgue.

## Cobertura por intervalos

A medida exterior de \(A\) é o ínfimo das somas dos comprimentos de coberturas enumeráveis por intervalos abertos. Um único ponto tem medida exterior 0, pois um intervalo de comprimento 0,001 o cobre. Os racionais em \([0,1]\) também têm medida exterior 0, porque são enumeráveis e a cada ponto pode ser atribuído um intervalo de comprimento \(\varepsilon/2^k\).

## Monotonicidade e subaditividade

Se \(A \subseteq B\), então \(m^*(A) \le m^*(B)\). Além disso, \(m^*(A \cup B) \le m^*(A) + m^*(B)\). Para \(A = [0,1]\) e \(B = [1,2]\), as duas medidas são ambas 1 e a soma é 2, que é a medida da união. A desigualdade pode ser estrita para conjuntos que se sobrepõem de maneira complicada.

## Da medida exterior à medida de Lebesgue

A medida exterior não é aditiva em todos os conjuntos. Um conjunto de Vitali construído a partir de um representante de cada classe lateral dos racionais tem medida exterior positiva, e seu complemento tem medida exterior 1. Os dois números somam mais que 1, que é a medida do intervalo. Restringir aos conjuntos que dividem aditivamente todo conjunto de teste elimina a patologia e produz a medida de Lebesgue.

A medida exterior cobre primeiro e faz perguntas depois, e as perguntas são respondidas pelo critério de divisão.
