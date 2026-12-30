# O esquema de Crank-Nicolson

Crank-Nicolson faz a média dos operadores explícito e implícito nos dois níveis de tempo. É de segunda ordem no tempo e incondicionalmente estável, o que o torna um padrão para difusão.

## A média

O esquema usa \(\theta=1/2\), de modo que cada lado carrega metade do operador espacial. A atualização resolve \((I-\tfrac{r}{2}L)u^{n+1}=(I+\tfrac{r}{2}L)u^{n}\).

## Ordem

O erro de truncamento no tempo se cancela até a segunda ordem. O preço é um sistema linear a cada passo.

## Comportamento

Passos muito grandes produzem transientes oscilatórios perto de dados iniciais com variações bruscas, mesmo que o esquema seja estável. Alguns passos totalmente implícitos no início os amortecem.

Para verificar seu entendimento, divida o operador pela metade, cancele o termo de primeira ordem e reconheça a oscilação.

Crank-Nicolson é a regra do ponto médio aplicada a um operador espacial rígido.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo se recusar a convergir, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um erro de sinal ou de ordem das operações, não uma aproximação.
