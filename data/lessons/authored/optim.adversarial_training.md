# Treinamento adversarial

O treinamento adversarial minimiza a perda contra a pior perturbação de entrada dentro de um pequeno conjunto. O problema interno é um ataque e o problema externo é o treinamento, de modo que o método é um problema minimax no espaço de entrada.

## O ataque interno

Alguns passos de gradiente projetado encontram uma perturbação que maximiza a perda enquanto permanece dentro da bola permitida. O número de passos equilibra a força do ataque contra o tempo de treinamento.

## O objetivo externo

O gradiente de treinamento é tomado na entrada perturbada, e não na entrada limpa. O modelo, portanto, aprende uma fronteira de decisão que tem margem nas direções perturbadas.

## O trade-off

A acurácia robusta em entradas perturbadas geralmente custa acurácia em entradas limpas. O tamanho do conjunto de perturbações determina tanto a garantia quanto o preço, e nenhum dos dois é gratuito.

Para verificar seu entendimento, permita uma pequena bola, treine na entrada perturbada e meça a acurácia em entradas limpas.

O treinamento adversarial é um problema minimax cujo passo interno é uma busca local, e o orçamento de perturbação é a variável de projeto que define o trade-off.
