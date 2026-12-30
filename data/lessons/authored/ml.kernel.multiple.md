# Aprendizado de múltiplos kernels

O aprendizado de múltiplos kernels combina vários kernels em um só. Os pesos da combinação são aprendidos junto com o classificador, em vez de serem fixados de antemão.

## A combinação

O kernel combinado é uma soma ponderada não negativa de kernels base. Normalmente, impõe-se que os pesos somem um.

## O custo

Cada kernel base fornece uma matriz de Gram \(n \times n\). Com \(k\) kernels, o armazenamento é de \(k n^2\) entradas antes da otimização.

## O propósito

Kernels diferentes captam noções de similaridade diferentes. Aprender os pesos seleciona as noções úteis para a tarefa.

Para verificar seu entendimento, pondere a soma, conte as matrizes de Gram e compare as visões dos kernels.

O aprendizado de múltiplos kernels escolhe a similaridade em vez de assumi-la.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
