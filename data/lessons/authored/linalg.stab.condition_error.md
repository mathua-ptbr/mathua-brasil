# Condicionamento de erros

O número de condição amplifica perturbações nos dados em perturbações na solução. É o fator que separa um algoritmo estável de uma resposta precisa.

## Amplificação

Uma perturbação relativa nos dados de tamanho delta pode produzir uma perturbação relativa na solução de tamanho kappa vezes delta. O número de condição é a razão no pior caso.

## Dígitos

Se o número de condição tem d dígitos decimais, aproximadamente d dígitos da resposta podem ser perdidos. Esta é a leitura prática do limitante.

## Geometria

O número de condição mede o quão próxima a matriz está de ser singular. Um valor grande significa que algumas direções estão quase colapsadas.

Para verificar seu entendimento, perturbe os dados, conte os dígitos de kappa e meça a quase-singularidade.

O condicionamento é uma propriedade do problema, e nenhum algoritmo pode removê-lo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
