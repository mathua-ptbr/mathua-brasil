# Ordenação por não dominância

A ordenação por não dominância atribui a cada ponto um número de frente. A primeira frente é a frente de Pareto, e as frentes seguintes são o melhor do que resta.

## Frentes

Remova a primeira frente e ordene o restante novamente. Repetir a remoção particiona cada ponto conforme quantas camadas o separam da frente.

## A primeira frente

Um ponto está na primeira frente quando nenhum outro ponto o domina. Empates são permitidos, então a frente pode conter pontos que não dominam uns aos outros.

## Frentes posteriores

Um ponto na segunda frente é dominado apenas por pontos da primeira. O número da frente é, portanto, uma medida de quão longe um ponto está da otimalidade.

Para verificar seu entendimento, remova uma frente, identifique a frente um e atribua um número de frente.

Ordenar em frentes transforma uma ordem parcial em um ranking que um operador de seleção pode usar.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
