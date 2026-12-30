# Erro padrão de Monte Carlo

O erro padrão de uma média de Monte Carlo cai com a raiz quadrada do número de amostras. Quatro vezes mais amostras reduzem o erro pela metade, qualquer que seja a dimensão.

## A fórmula

Para amostras independentes com variância \(\sigma^{2}\), a média tem erro padrão \(\sigma/\sqrt{n}\). A estimativa é não viesada.

## Taxa

Para ganhar um dígito decimal de precisão são necessárias cem vezes mais amostras. A taxa não se degrada com a dimensão, o que é a vantagem do método.

## Estimação

A variância amostral substitui o \(\sigma^{2}\) desconhecido. O resultado é ele próprio ruidoso, então intervalos de confiança usam um quantil t para n pequeno.

Para verificar seu entendimento, divida pela raiz do número de amostras, quadruplique as amostras e substitua a variância amostral.

A taxa da raiz quadrada é tanto a garantia quanto a limitação do método de Monte Carlo.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
