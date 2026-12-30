# RMSProp

O RMSProp divide o gradiente pela raiz da média dos quadrados dos gradientes recentes, com decaimento. Ele corrige o passo que encolhe do Adagrad em execuções longas.

## O denominador

Uma média com decaimento dos quadrados dos gradientes é atualizada a cada passo. Sua raiz quadrada, mais uma pequena constante, divide o gradiente, de modo que coordenadas com gradientes consistentemente grandes recebem passos menores.

## O decaimento

Um decaimento próximo de um dá uma memória longa e um denominador suave. Um decaimento menor reage mais rápido a mudanças recentes e é mais sensível a picos no gradiente.

## Comparação com o Adagrad

O Adagrad acumula todos os quadrados passados, então seu denominador cresce sem limite e o passo decai até zero. O RMSProp esquece os quadrados antigos, então o denominador se estabiliza e o passo permanece utilizável.

Para verificar seu entendimento, faça a média dos quadrados dos gradientes, escolha uma memória longa e esqueça os quadrados antigos.

O RMSProp mantém o escalonamento por coordenada do Adagrad e acrescenta o esquecimento, que é o que o torna prático para execuções longas de treinamento.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo se recusar a se estabilizar, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
