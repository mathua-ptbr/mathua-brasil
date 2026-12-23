# Funções booleanas

## De tabelas-verdade a funções

Uma função booleana recebe n bits de entrada e retorna um bit de saída. Seu comportamento é completamente descrito por uma tabela-verdade com 2 elevado a n linhas, uma para cada atribuição das entradas.

Duas funções são iguais quando coincidem em todas as linhas. Uma fórmula é apenas uma descrição de uma função; fórmulas diferentes podem descrever a mesma função.

O número de funções possíveis cresce muito rapidamente com n, e é por isso que as funções booleanas costumam ser descritas por fórmulas ou por uma lista das linhas em que a saída é um.

## Mintermos e formas normais

Cada linha em que a saída é um contribui com um mintermo, uma conjunção que é verdadeira exatamente naquela atribuição. Unir os mintermos com OU dá a forma normal disjuntiva.

O número de mintermos é o número de uns na tabela-verdade. Uma função sem mintermos é a constante zero, e uma função em que toda linha é um mintermo é a constante um.

Simplificar uma forma normal significa encontrar uma fórmula mais curta para o mesmo conjunto de linhas.

## Contagem e avaliação

Contar os uns em uma tabela é a maneira mais direta de identificar uma função booleana. Calcular o valor de uma fórmula em uma atribuição é o mesmo processo na direção oposta.

Use a precedência padrão NÃO, depois E, depois OU, e coloque parênteses em qualquer coisa incomum. Uma única linha errada já é suficiente para mudar a função.

Essas habilidades dão suporte a circuitos, satisfatibilidade e codificação, em que o conjunto exato de atribuições que aceitam é o objeto de interesse.
