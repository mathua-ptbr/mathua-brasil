# Tratabilidade por parâmetro fixo

Um problema é tratável por parâmetro fixo quando pode ser resolvido em tempo \(f(k)\cdot n^{c}\) para um parâmetro \(k\) e uma constante \(c\). O custo exponencial fica confinado ao parâmetro.

## A definição

FPT exige que o tamanho da entrada apareça apenas polinomialmente. Um tempo de execução de \(n^k\) não é FPT porque o expoente depende do parâmetro.

## Kernels

Uma kernelização reduz uma instância a uma de tamanho limitado por uma função de \(k\) em tempo polinomial. Um problema com kernel é FPT.

## Exemplos

A cobertura de vértices parametrizada pelo tamanho da solução é FPT. O conjunto independente não se sabe se é, e é por isso que a escolha do parâmetro importa.

Para verificar seu entendimento, separe parâmetro de tamanho, reduza em tempo polinomial e parametrize a cobertura de vértices.

A complexidade parametrizada explica por que alguns problemas NP-difíceis são fáceis em instâncias reais: a dificuldade está em um parâmetro pequeno que pode ser isolado.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
