# Método de Newton

**Método de Newton:** siga a reta tangente à função no palpite atual até o eixo, usando $x_{k+1} = x_k - f(x_k)/f'(x_k)$.

## Seguindo a tangente

Newton substitui a função nas proximidades do palpite atual pela sua reta tangente e toma o ponto em que essa reta cruza o eixo como o próximo palpite. Onde a função está próxima de ser linear, a tangente é um bom modelo, de modo que o palpite melhora rapidamente. O passo é o valor da função dividido pela derivada, subtraído do ponto atual.

## Resolvido: um passo para uma raiz quadrada

Para resolver a equação em que o quadrado de x é igual a c, a derivada é duas vezes x, e o passo de Newton se simplifica para a média entre o palpite atual e c dividido por ele. Para c igual a dois e um palpite inicial de um, o próximo palpite é um e meio, e depois aproximadamente um e quatro décimos. Cada passo praticamente dobra o número de dígitos corretos.

## Convergência quadrática e seu preço

Perto de uma raiz simples, o método de Newton dobra o número de dígitos corretos a cada passo, uma taxa chamada de convergência quadrática. Ele paga por isso com a derivada, que deve existir e ser diferente de zero, e com um palpite inicial suficientemente próximo da raiz. Longe da raiz, a tangente pode apontar mal, e o método pode ultrapassar o alvo ou divergir.
