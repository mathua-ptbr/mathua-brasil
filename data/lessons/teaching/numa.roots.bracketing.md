# Métodos de bracketing versus métodos abertos

**Métodos de bracketing versus métodos abertos:** os métodos de bracketing mantêm uma mudança de sinal e têm convergência garantida, enquanto os métodos abertos usam um ou dois chutes iniciais e podem convergir mais rápido, mas podem divergir.

## As duas famílias

Um método de bracketing precisa de dois pontos onde a função tem sinais opostos, o que garante uma raiz entre eles por continuidade, e ele nunca perde essa garantia. Um método aberto precisa apenas de chutes iniciais e segue uma fórmula, de modo que pode se mover para qualquer lugar. O bracketing é uma promessa; o método aberto é uma aposta que geralmente compensa.

## Resolvido: uma falha do método aberto

O método de Newton falha quando a derivada em um chute é zero, porque o passo se torna infinito. Ele também pode saltar para longe da raiz quando a reta tangente é quase horizontal. Um método de bracketing aplicado ao mesmo problema simplesmente continuaria dividindo pela metade um intervalo válido e ainda chegaria ao resultado, mais lentamente, mas com certeza.

## Escolhendo um método

Na prática, muitas vezes começa-se com um bracketing para localizar uma raiz de forma aproximada e depois se passa para um método aberto para refiná-la rapidamente. O bracketing fornece a garantia e o chute inicial; o método aberto fornece a velocidade. Os métodos híbridos formalizam isso recorrendo à bissecção sempre que um passo de Newton ou da secante sairia do bracketing.
