# Sistemas em paralelo

Um sistema em paralelo funciona quando pelo menos um componente funciona, então a redundância aumenta a confiabilidade.

## Confiabilidade

Para componentes independentes, a probabilidade de falha é o produto das probabilidades de falha dos componentes, então a confiabilidade é um menos esse produto.

## Dois componentes

Dois componentes em paralelo dão \(R_1+R_2-R_1R_2\), que é pelo menos a confiabilidade de cada componente.

## Limite

Adicionar componentes empurra a confiabilidade em direção a um, mas com retornos decrescentes.

Para verificar seu entendimento, multiplique as probabilidades de falha, some as confiabilidades e adicione um componente.

Sistemas em paralelo multiplicam as probabilidades de falha.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
