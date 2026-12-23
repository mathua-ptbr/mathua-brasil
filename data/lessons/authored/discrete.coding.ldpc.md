# Códigos LDPC

Um código de verificação de paridade de baixa densidade tem uma matriz de verificação de paridade esparsa. A esparsidade torna a propagação de crenças iterativa barata, e códigos bem projetados se aproximam do limite de Shannon.

## A matriz de verificação de paridade

As palavras-código são os vetores ortogonais a cada linha de uma matriz esparsa \(H\). Cada linha é uma verificação de paridade sobre um pequeno conjunto de bits.

## Decodificação iterativa

Nós de variável e nós de verificação trocam mensagens ao longo das arestas de um grafo bipartido. Cada rodada melhora as estimativas a posteriori.

## A taxa

Para uma matriz de verificação \(m\times n\) de posto \(m\), a taxa do código é \((n-m)/n\). A esparsidade mantém tanto a memória quanto o trabalho por rodada lineares.

Para verificar seu entendimento, verifique uma palavra-código, envie mensagens de variável e subtraia o posto.

Os códigos LDPC trocam estrutura algébrica por estrutura de grafo. Seu desempenho vem da passagem de mensagens em um grafo esparso, e não de um decodificador de forma fechada.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
