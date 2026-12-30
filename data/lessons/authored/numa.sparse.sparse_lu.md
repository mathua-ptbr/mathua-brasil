# Fatoração LU esparsa

A LU esparsa calcula \(PAQ=LU\) mantendo os fatores tão esparsos quanto a ordenação permitir. A fase simbólica prevê o padrão e a fase numérica preenche os valores.

## Duas fases

A fatoração simbólica calcula a árvore de eliminação e o padrão de não zeros. A fatoração numérica então calcula os valores sem qualquer nova busca de padrão.

## Pivoteamento

O pivoteamento parcial com limiar mantém os multiplicadores limitados enquanto restringe o afastamento da ordem escolhida. Estabilidade e esparsidade puxam em direções opostas.

## Custo

O trabalho é proporcional ao número de não zeros em \(L\) e \(U\), não a \(n^{3}\). Para uma matriz em banda, é proporcional a \(n\) vezes o quadrado da largura de banda.

Para verificar seu entendimento, construa a árvore de eliminação, limite os multiplicadores e conte os não zeros dos fatores.

Uma fatoração esparsa é planejada antes de ser calculada.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
