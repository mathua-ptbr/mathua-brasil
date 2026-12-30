# Soluções fracas

Uma solução fraca transfere as derivadas para uma função teste suave, de modo que uma solução não precisa ter duas derivadas clássicas. A definição estende as equações do calor e da onda a dados que nenhuma solução clássica poderia aceitar.

## Funções teste

Uma função teste é suave e se anula fora de um conjunto compacto contido no domínio do espaço-tempo. Multiplicar a equação pela função teste e integrar deixa cada termo com significado para uma solução com apenas uma derivada.

## Integração por partes

Cada derivada sobre a solução é transferida para a função teste, com uma troca de sinal a cada transferência. Os termos de fronteira desaparecem porque a função teste se anula perto da fronteira, e é por isso que nenhuma condição de contorno precisa ser imposta ao espaço de teste.

## Existência

Uma aproximação de Galerkin em subespaços de dimensão finita produz soluções fracas, e o teorema de Lax-Milgram fornece existência e unicidade para uma forma bilinear coerciva. A regularidade elíptica então recupera a suavidade clássica quando os dados permitem.

Para verificar sua compreensão, escolha uma função teste de suporte compacto, transfira cada derivada e construa o subespaço de Galerkin.

A formulação fraca é a versão que um método de elementos finitos de fato discretiza, portanto é a definição com consequências numéricas.
