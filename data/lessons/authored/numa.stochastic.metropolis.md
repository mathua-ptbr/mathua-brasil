# Metropolis-Hastings

O Metropolis-Hastings constrói uma cadeia de Markov cuja distribuição estacionária é a distribuição-alvo. Uma proposta é aceita com uma probabilidade que corrige a assimetria da proposta.

## Aceitação

Aceite com probabilidade \(\min(1,\pi(y)q(x\mid y)/\pi(x)q(y\mid x))\). Uma proposta simétrica cancela a razão das densidades de proposta.

## Balanço detalhado

A regra de aceitação é escolhida de modo que a cadeia satisfaça o balanço detalhado. Essa condição torna a distribuição-alvo estacionária sem conhecer sua constante de normalização.

## Ajuste

Uma proposta muito pequena aceita quase tudo, mas se move lentamente. Uma proposta muito grande é rejeitada constantemente; uma taxa de aceitação próxima de um quarto é um alvo comum em dimensão alta.

Para verificar seu entendimento, forme a razão do alvo, enuncie o balanço detalhado e diagnostique a mistura lenta.

A razão de aceitação é o que transforma uma proposta arbitrária na distribuição-alvo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
