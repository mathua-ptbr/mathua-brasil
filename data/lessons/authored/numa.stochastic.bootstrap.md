# O bootstrap

O bootstrap estima a variabilidade amostral reamostrando os dados observados. Ele substitui um erro padrão analítico pela dispersão de muitas estatísticas reamostradas.

## O procedimento

Extraia B amostras de tamanho n com reposição a partir dos dados, calcule a estatística em cada uma e use a dispersão das réplicas. A amostra original faz o papel da população.

## Erro padrão

O erro padrão do bootstrap é o desvio padrão das réplicas. Ele converge para a estimativa usual à medida que B cresce.

## Limites

O método falha para estatísticas de ordem extremas e para dados dependentes sem um esquema de reamostragem adequado. Um bootstrap em blocos preserva a dependência.

Para verificar sua compreensão, reamostre com reposição, tome a dispersão das réplicas e reconheça uma estatística de ordem.

O bootstrap trata a amostra como uma população substituta e a reamostra.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
