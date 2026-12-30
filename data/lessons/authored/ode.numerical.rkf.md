# Métodos de Runge-Kutta-Fehlberg

Os métodos de Runge-Kutta-Fehlberg calculam duas aproximações de ordens diferentes a partir dos mesmos estágios. A diferença entre elas estima o erro local.

## Calcular o par embutido

O método avalia vários estágios e os combina em uma estimativa de quarta ordem e outra de quinta ordem. As duas estimativas compartilham os valores dos estágios. A estimativa de ordem mais alta costuma ser a que é levada adiante.

## Estimar o erro local

A diferença entre as duas estimativas é a estimativa do erro local. Ela é comparada com a tolerância solicitada. Uma diferença grande exige um passo menor.

## Escolher o próximo passo

Escale o passo pela tolerância dividida pela estimativa do erro elevada a um sobre a diferença de ordens. O expoente usual é um quinto. Limite o fator para que o passo não salte longe demais em uma única atualização.

Uma resposta completa enuncia a relação que governa o método, substitui os valores dados e lê o resultado na linguagem do problema. Quando houver um segundo método disponível, compare os dois resultados antes de passar para a próxima questão. As três seções formam uma única cadeia, e a sequência de exercícios pede uma família de cada seção, para que o estudante mantenha conectadas a definição, a computação e a interpretação.
