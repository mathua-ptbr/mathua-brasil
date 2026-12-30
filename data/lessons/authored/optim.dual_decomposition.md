# Decomposição dual

Quando as restrições acoplam blocos apenas por meio de preços, o dual se separa em subproblemas independentes. Cada bloco então resolve seu próprio problema ao preço corrente.

## Separar o objetivo

O objetivo é uma soma de objetivos de blocos e o acoplamento aparece apenas nas restrições compartilhadas. Relaxar essas restrições com multiplicadores remove o acoplamento.

## O preço dual

Cada restrição compartilhada carrega um preço. Dados os preços, cada bloco minimiza sua própria lagrangiana sem olhar para os outros blocos.

## Coordenar os subproblemas

Uma atualização mestra aumenta ou diminui os preços a partir das respostas dos subproblemas. Os blocos nunca trocam dados diretamente, apenas preços.

Para verificar seu entendimento, fixe o preço compartilhado, multiplique cada restrição compartilhada por seu preço e conte os blocos.

A decomposição dual exige que o acoplamento seja linear. Um acoplamento não linear deixaria os subproblemas dependentes entre si.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
