# Programas lineares como programas de cone

Um programa linear já é cônico: suas variáveis vivem em um cone cujo único membro é um raio. A reformulação importa porque um único solucionador de cones pode então ler ambos os modelos.

## Um programa linear na forma cônica

Cada variável livre se torna a diferença de duas entradas não negativas, e cada folga se torna uma entrada não negativa por si só. O vetor inteiro fica no ortante não negativo, que é um cone.

## O cone escalar

Um cone de segunda ordem unidimensional contém todo escalar t com t pelo menos a norma de um vetor vazio, então todo número não negativo se qualifica. É por isso que um programa linear é um programa de cone de segunda ordem especial.

## O que a reformulação traz

A forma cônica expõe quais restrições são cônicas e quais são lineares. Um solucionador pode então compartilhar um único sistema de Newton entre os dois tipos e reutilizar o mesmo certificado de inviabilidade.

Para verificar seu entendimento, divida cada variável livre em duas partes não negativas, compare o escalar com a norma da cauda vazia e conte as restrições originais.

Trate o ortante não negativo como o cone base. Um modelo linear é então um programa de cone sem bloco de cone não linear, que é o caso mais barato de resolver.
