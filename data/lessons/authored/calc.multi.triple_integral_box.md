# Integrais triplas sobre uma caixa

## Três integrais aninhadas

Uma integral sobre uma caixa retangular é três integrais comuns aplicadas sucessivamente:

\[\int_0^a\!\int_0^b\!\int_0^c f(x,y,z)\,dz\,dy\,dx.\]

Cada integral interna produz uma função das variáveis restantes, de modo que o trabalho consiste em escolher uma ordem que deixe o integrando mais simples em cada etapa.

## Separando o integrando

Quando o integrando não depende de uma variável, a integral dessa variável é apenas o comprimento do seu intervalo. Para \(f(x,y,z) = x\) sobre uma caixa de lados \(a\), \(b\) e \(c\), as integrais em \(z\) e \(y\) contribuem com \(c\) e \(b\), restando \(bc\int_0^a x\,dx = bca^2/2\). Com \(a = 4\), \(b = 2\), \(c = 3\), isso dá \(2 \cdot 3 \cdot 16/2 = 48\).

Um integrando produto \(g(x)h(y)k(z)\) separa-se completamente, de modo que a integral tripla é o produto de três integrais simples, que é a mesma fatoração que torna independente uma distribuição conjunta contínua.

## Volumes a partir do integrando constante

Com o integrando 1, a integral tripla é o volume da região e, sobre uma caixa, esse volume é o produto dos comprimentos dos lados. Todo outro uso é um volume ponderado: a densidade integrada sobre um sólido fornece sua massa, e \(x\) integrado sobre ele fornece o primeiro momento que localiza o centro de massa.
