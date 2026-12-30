# Programas quadráticos

Um programa quadrático minimiza um objetivo quadrático sujeito a restrições lineares. É o problema com restrições mais simples que tem um objetivo curvo.

## A forma

O objetivo é meio x transposto H x mais c transposto x, e as restrições são lineares. Uma matriz H semidefinida positiva torna o problema convexo.

## O sistema KKT

No ótimo, o gradiente é equilibrado por uma combinação dos gradientes das restrições ativas. Os multiplicadores das restrições inativas são nulos.

## Como resolver

Os métodos de conjunto ativo adicionam e removem restrições. Os métodos de ponto interior resolvem uma sequência de problemas suaves e costumam ser mais rápidos em instâncias grandes.

Para verificar sua compreensão, calcule o valor do objetivo, monte a condição de estacionariedade e dê um passo de conjunto ativo.

Um programa quadrático é a ferramenta central por trás de modelos de carteira, controle e ajuste.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
