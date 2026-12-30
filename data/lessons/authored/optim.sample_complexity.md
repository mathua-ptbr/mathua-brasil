# Complexidade amostral

A complexidade amostral conta as amostras necessárias para atingir uma precisão desejada. Ela separa o custo estatístico do custo computacional.

## A taxa convexa

Para um objetivo fortemente convexo com variância limitada, o custo amostral para atingir uma precisão é proporcional a um sobre a precisão. A constante contém o número de condição e a variância.

## A troca por lote

Um lote maior reduz a variância, mas custa mais por passo. O número total de amostras é o número de passos vezes o tamanho do lote, e a melhor divisão depende do regime.

## A taxa não convexa

Sem convexidade, a garantia é de estacionariedade e o custo amostral escala como um sobre a precisão ao quadrado. Essa diferença é o preço do alvo mais fraco.

Para verificar sua compreensão, leia a precisão inversa, multiplique os passos pelo lote e eleve a precisão ao quadrado.

A complexidade amostral é a moeda da otimização estocástica, e o alvo decide a taxa de câmbio.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
