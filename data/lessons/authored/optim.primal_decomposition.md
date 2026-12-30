# Decomposição primal

A decomposição primal atribui a cada recurso compartilhado uma variável mestra. A mestra aloca, e os blocos otimizam dada a alocação.

## Blocos e acoplamento

Cada bloco tem variáveis locais e consome uma parcela de um recurso compartilhado. A soma das parcelas é a restrição de acoplamento.

## O problema mestra

A mestra escolhe as parcelas, conhecendo o valor de cada bloco como função de sua parcela. As funções de valor dos blocos são as peças que a mestra monta.

## Convergência

A mestra é um problema unidimensional por recurso quando as funções de valor são convexas. Uma busca linear ou um plano de corte então converge rapidamente.

Para verificar sua compreensão, conte os blocos independentes, conte os recursos compartilhados e some as parcelas alocadas.

A decomposição primal mantém os blocos viáveis a cada passo. A decomposição dual pode violar o acoplamento até que os preços se estabilizem.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
