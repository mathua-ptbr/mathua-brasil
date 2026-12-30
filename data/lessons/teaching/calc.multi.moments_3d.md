# Momentos e Centros de Massa em Três Dimensões

## Densidade e Massa

Um sólido com densidade \(\rho(x,y,z)\) tem massa igual à integral tripla da densidade sobre seu volume. Quando a densidade é constante, a massa é a densidade vezes o volume. Uma caixa com comprimentos de aresta \(a\), \(b\) e \(c\) tem, portanto, massa \(\rho abc\), que é o caso mais simples e uma verificação útil para uma integral mais complicada.

A densidade pode variar de ponto a ponto, então a massa nem sempre é o produto de uma única densidade por um volume. A integral soma as contribuições de pequenos pedaços, cada um com massa aproximadamente igual à densidade vezes o volume. Esse é o mesmo processo de limite que define a própria integral tripla.

## Primeiros Momentos

Os primeiros momentos medem onde a massa está localizada. O momento em relação ao plano \(xy\) é a integral de \(z\rho\), e o centro de massa tem coordenada \(z\) igual a esse momento dividido pela massa total. As outras duas coordenadas são definidas de forma análoga com \(x\) e \(y\).

Para uma caixa com densidade constante, o centro de massa é o centro geométrico. A coordenada \(z\) é metade da altura, então o primeiro momento é a massa vezes metade da altura. Isso concorda com a integral e fornece uma maneira rápida de verificar um cálculo antes de passar para um sólido mais geral.

## Momentos de Inércia

O momento de inércia em relação a um eixo mede a resistência à rotação. Em relação ao eixo \(z\), ele é a integral de \((x^2+y^2)\rho\), porque cada pedaço contribui em proporção ao quadrado de sua distância ao eixo. Para uma caixa de densidade constante, o resultado é \(\rho abc(a^2+b^2)/12\).

O fator doze vem da média do quadrado da distância sobre a caixa. O momento de inércia cresce com o quadrado dos comprimentos das arestas, então dobrar todas as dimensões multiplica o momento por quatro quando a densidade é fixa. Essas verificações de escala detectam muitos erros de álgebra na resposta final.
