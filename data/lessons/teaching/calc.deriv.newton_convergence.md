# Convergência do Método de Newton

**Método de Newton:** a iteração que parte de cada estimativa até onde sua reta tangente encontra o eixo, convergindo quadraticamente perto de uma raiz simples quando a função é suave.

## O passo e a planta

O método de Newton substitui a função, perto de uma estimativa, por sua reta tangente e salta para o ponto em que essa reta cruza o eixo. O passo é o valor da função dividido por sua derivada, subtraído da estimativa atual. Geometricamente, a estimativa é projetada ao longo da tangente e, perto de uma raiz simples, a tangente aponta quase diretamente para a raiz, de modo que cada passo aproximadamente eleva ao quadrado a distância. O método é o solucionador rápido padrão para equações, e a condição sobre a derivada de que a inclinação não se anule na raiz é o que impede o passo de explodir.

## Por que o erro é elevado ao quadrado

O erro após um passo é o erro anterior, elevado ao quadrado, multiplicado por um fator construído a partir da segunda e da primeira derivadas. Quando a função é duas vezes diferenciável e a inclinação na raiz não é zero, esse fator é limitado perto da raiz, de modo que o erro é aproximadamente elevado ao quadrado a cada passo. Elevar ao quadrado um número pequeno o torna drasticamente menor, e é essa a convergência quadrática que faz o método de Newton valer seu custo. O fator é a razão entre curvatura e inclinação, então uma função quase reta converge mais rapidamente.

## Quando ele falha

O método de Newton pode entrar em ciclo, divergir ou convergir para uma raiz diferente. Uma derivada nula perto da estimativa torna o passo enorme. Um ponto de partida ruim pode lançar a iteração para longe da raiz pretendida, e uma função com várias raízes pode convergir para uma que o solucionador não queria. As correções usuais são um bom intervalo inicial obtido pelo teorema do valor intermediário, um passo amortecido que se recusa a sair do intervalo e uma verificação sobre a derivada. A prova de convergência é local, então um início ruim anula sua garantia.
