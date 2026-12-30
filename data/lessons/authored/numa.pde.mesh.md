# Refinamento de malha

O refinamento de malha reduz o tamanho da célula onde a precisão é necessária. Para uma solução suave, o erro cai a uma taxa determinada pelo grau do polinômio e pela norma utilizada.

## h e p

O refinamento h subdivide as células e mantém o grau fixo. O refinamento p aumenta o grau em células fixas; ambos reduzem o erro, com consequências diferentes de esparsidade.

## Taxa de erro

Para elementos lineares por partes na norma de energia, o erro é \(O(h)\). Na norma \(L^{2}\), é \(O(h^{2})\).

## Adaptatividade

Um estimador de erro marca as células com o maior erro local. Refinar apenas essas células atinge uma precisão desejada com muito menos incógnitas do que o refinamento uniforme.

Para verificar seu entendimento, subdivida as células, reduza o tamanho da célula pela metade e estime o erro local.

O refinamento é uma escolha entre células menores, grau mais alto e melhor posicionamento.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
