# Média estocástica

Fazer a média das iteradas de um método estocástico reduz a variância da estimativa final sem alterar os passos.

## A média

O ponto retornado é a média das iteradas, e não a última iterada. A média cancela parte do ruído que o último ponto carrega.

## Variância

Fazer a média de muitas iteradas aproximadamente independentes divide sua variância pela contagem. O benefício é maior quando os passos são pequenos e as iteradas estão próximas.

## Ponderação

Uma média uniforme trata cada iterada igualmente. Uma média ponderada pode favorecer as iteradas posteriores quando as iniciais estão longe da solução.

Para verificar seu entendimento, faça a média de duas iteradas, divida a variância e escolha os pesos.

Fazer a média é a redução de variância mais barata disponível uma vez que as iteradas existem.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
