# GMRES

O GMRES minimiza o resíduo sobre um subespaço de Krylov. É o método de Krylov padrão para sistemas não simétricos.

## Minimização

No passo k, o GMRES escolhe o vetor de Krylov cujo resíduo tem a menor norma. O problema de mínimos quadrados é resolvido na base de Arnoldi.

## Resíduo

A norma do resíduo está disponível a partir do problema de mínimos quadrados sem formar o iterado. Isso torna o teste de parada barato.

## Reinicialização

O GMRES completo armazena k vetores da base. Uma versão reinicializada mantém apenas m vetores e perde a otimalidade da recorrência mais longa.

Para verificar seu entendimento, minimize o resíduo, leia a norma do resíduo e limite o tamanho da base.

O GMRES troca armazenamento por otimalidade, e a reinicialização troca a otimalidade de volta por armazenamento.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, refaça-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
