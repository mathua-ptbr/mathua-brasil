# A iteração de Lanczos

A iteração de Lanczos constrói uma matriz tridiagonal a partir de um operador simétrico com uma recorrência de três termos. Cada passo precisa de um produto matriz-vetor e mantém apenas os dois últimos vetores da base.

## A recorrência

\(\beta_j q_{j+1}=Aq_j-\alpha_j q_j-\beta_{j-1}q_{j-1}\). A ortogonalidade é herdada da simetria, em vez de ser imposta por reortogonalização.

## O problema projetado

Após \(k\) passos, os autovalores da matriz tridiagonal \(k\times k\) estimam os autovalores extremos de \(A\). As estimativas melhoram à medida que \(k\) cresce.

## Custo

O método custa \(k\) produtos matriz-vetor e armazena três vetores. É por isso que ele se adequa a problemas esparsos muito grandes, nos quais uma fatoração é impossível.

Para verificar seu entendimento, escreva a recorrência de três termos, forme a matriz tridiagonal e conte os produtos matriz-vetor.

Lanczos troca uma fatoração completa por uma sequência de projeções baratas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
