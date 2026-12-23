# Erro reverso

O erro reverso pergunta qual problema próximo a resposta calculada resolve exatamente. Um erro reverso pequeno significa que o algoritmo é estável, qualquer que seja o erro direto.

## Definição

O erro reverso é a menor perturbação dos dados para a qual a resposta calculada é exata. Ele é medido em relação à escala dos dados.

## Estabilidade

Um algoritmo é reversamente estável quando seu erro reverso é da ordem do épsilon de máquina. A eliminação de Gauss com pivoteamento parcial tem essa propriedade na prática.

## Transferência

O erro direto é limitado pelo número de condição multiplicado pelo erro reverso. Um algoritmo estável em um problema mal-condicionado ainda pode retornar uma resposta ruim.

Para verificar seu entendimento, perturbe os dados, compare com o épsilon e multiplique pelo número de condição.

O erro reverso atribui o arredondamento ao problema, e o número de condição atribui o restante à sensibilidade do problema.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem das operações, não uma aproximação.
