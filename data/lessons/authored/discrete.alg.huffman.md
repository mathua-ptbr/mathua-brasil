# Codificação de Huffman

A codificação de Huffman constrói um código de prefixo ótimo ao mesclar repetidamente os dois símbolos menos frequentes. A frequência do nó mesclado é a soma delas, e a árvore final é lida como palavras-código binárias.

## A mesclagem gulosa

Comece com uma folha por símbolo, ponderada pela frequência. Mescle os dois menores pesos, insira o pai e repita até que reste uma única raiz.

## Códigos de prefixo

As folhas carregam os símbolos, então nenhuma palavra-código é prefixo de outra. Assim, um fluxo pode ser decodificado sem separadores.

## Otimalidade

Um argumento de troca mostra que os dois símbolos menos frequentes podem ser colocados na profundidade máxima, o que justifica cada mesclagem gulosa.

Para verificar sua compreensão, tome os dois menores pesos, coloque os símbolos nas folhas e troque o par mais profundo.

A árvore de Huffman é ótima entre os códigos de prefixo para as frequências dadas. O algoritmo é um exemplo claro de escolha gulosa provada por troca.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
