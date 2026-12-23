# Caminhadas Aleatórias

**Caminhada aleatória:** a soma parcial $S_n$ de uma sequência de passos independentes, cada um igual a mais um com certa probabilidade $p$ e igual a menos um caso contrário.

## Passos e somas parciais

Uma caminhada aleatória acumula incrementos independentes, de modo que sua média e sua variância crescem linearmente com o número de passos. Cada passo contribui com a mesma média e a mesma variância, e a independência faz com que as variâncias se somem. Essa acumulação linear é o que distingue uma caminhada de um processo estacionário.

## Resolvido: variância após vários passos

Um passo é igual a mais um com probabilidade um meio e igual a menos um caso contrário, portanto tem média zero e variância um. Após dez passos, a soma tem variância dez, porque variâncias independentes se somam. Quando as probabilidades dos passos são desiguais, a variância por passo é quatro vezes o produto das duas probabilidades, e a caminhada também adquire uma deriva (tendência).

## Recorrência e transitoriedade

A caminhada simétrica simples em uma dimensão retorna ao seu ponto de partida quase certamente e o faz infinitas vezes. A mesma caminhada na rede bidimensional também é recorrente, mas em três dimensões ela se torna transiente e pode nunca retornar. Essa mudança de comportamento conforme a dimensão é um dos fatos mais surpreendentes do assunto e não é visível apenas pela intuição unidimensional.
