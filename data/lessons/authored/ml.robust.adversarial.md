# Exemplos adversariais

Um exemplo adversarial é uma entrada perturbada de modo que um modelo mude sua previsão. A perturbação é geralmente pequena em uma norma escolhida, de modo que um humano não vê diferença.

## O orçamento de perturbação

Um orçamento \(\ell_\infty\) de \(\epsilon\) permite que cada coordenada se desloque no máximo \(\epsilon\). A bola tem comprimento de lado \(2\epsilon\) em cada dimensão.

## O método do sinal do gradiente rápido

Um passo desloca cada coordenada em \(\epsilon\) no sentido do sinal do gradiente. O passo custa uma passagem reversa.

## A transferência

As perturbações frequentemente transferem entre modelos treinados na mesma tarefa. A transferência é o motivo pelo qual um ataque não precisa conhecer os pesos do alvo.

Para verificar seu entendimento, defina a norma, calcule o gradiente e ataque um substituto.

Os exemplos adversariais exploram a sensibilidade local de um modelo treinado.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
