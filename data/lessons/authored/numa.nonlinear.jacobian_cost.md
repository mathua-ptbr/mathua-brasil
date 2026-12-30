# Montagem do jacobiano

Montar um jacobiano pode dominar o custo de um passo de Newton. Diferenças finitas precisam de uma perturbação por incógnita, enquanto a diferenciação automática paga um fator constante.

## Diferenças finitas

Uma diferença progressiva precisa de \(n+1\) avaliações para n incógnitas, ou \(2n\) para uma diferença central. A precisão é \(O(h)\) ou \(O(h^{2})\).

## Diferenciação automática

O modo direto propaga uma direção por passagem, então um jacobiano completo custa n passagens. O modo reverso fornece uma linha por passagem, o que é adequado para muitos resíduos e poucas incógnitas.

## Estrutura

Um jacobiano esparso precisa de muito menos perturbações quando as colunas compartilham um padrão de esparsidade. A coloração de grafos agrupa colunas compatíveis.

Para verificar seu entendimento, conte as avaliações progressivas, use o modo direto e colore as colunas.

O jacobiano mais barato é aquele que explora a estrutura do resíduo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
