# Critério de Carathéodory

O critério de Carathéodory decide quais conjuntos são mensuráveis. Um conjunto é mensurável quando divide aditivamente todo conjunto de teste.

## Dividindo conjuntos de teste

Um conjunto \(E\) é mensurável quando \(m^*(A) = m^*(A \cap E) + m^*(A \cap E^c)\) para todo conjunto \(A\). Tome \(E = [0,1]\) e \(A = [0,2]\). As duas partes têm medidas 1 e 1, que somam 2. Todo intervalo passa no teste.

## A sigma-álgebra

Os conjuntos que passam no teste formam uma sigma-álgebra. Ela contém o conjunto vazio e é fechada sob complementos. Também é fechada sob uniões enumeráveis. Um conjunto nulo passa trivialmente, porque \(m^*(A \cap E) = 0\) e a outra parte já tem medida \(m^*(A)\).

## Conjuntos mensuráveis

A aditividade enumerável decorre para conjuntos mensuráveis, e intervalos, conjuntos abertos e conjuntos fechados são todos mensuráveis. Um conjunto de Vitali falha no teste: algum conjunto de teste \(A\) é dividido em partes cujas medidas exteriores somam mais que \(m^*(A)\). O critério é, portanto, uma restrição genuína e não uma formalidade.

O critério de Carathéodory converte a aditividade em um teste local, e o teste é o que faz dos conjuntos mensuráveis uma sigma-álgebra.
