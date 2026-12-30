# O método do subgradiente

Um método do subgradiente substitui o gradiente por qualquer subgradiente. O passo deve diminuir ao longo do tempo porque um subgradiente não é uma direção de descida.

## A regra do passo

A atualização se move contra um subgradiente escolhido, escalonado pelo passo. Diferentemente da descida do gradiente, o novo ponto pode ter um valor da função objetivo maior.

## Passos decrescentes

Uma sequência de passos somável com soma dos quadrados divergente garante convergência. Um passo constante converge apenas para uma vizinhança do ótimo.

## A taxa de convergência

O melhor valor da função objetivo após k passos está dentro de uma constante sobre a raiz quadrada de k. A taxa é mais lenta do que a descida do gradiente suave, o que é o custo da hipótese mais fraca.

Para verificar sua compreensão, escolha a regra do passo, escolha um subgradiente e calcule a raiz quadrada do número de iterações.

O método é robusto e barato, um subgradiente por iteração. É o recurso quando nenhuma estrutura suave está disponível.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se estabilizar, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
