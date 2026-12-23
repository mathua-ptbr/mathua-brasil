# Distância no plano complexo

O módulo \(|z - w|\) é a distância entre dois números complexos, porque a subtração representa o deslocamento de \(w\) até \(z\), e o módulo mede o seu comprimento. O plano complexo então herda todas as ferramentas da geometria euclidiana.

## Diferenças como deslocamentos

Subtrair números complexos subtrai as partes, então \(z - w\) é o vetor de \(w\) até \(z\). Esse vetor não depende da origem: deslocar ambos os pontos pela mesma quantidade deixa a diferença inalterada.

É por isso que os problemas de distância são escritos como módulos. O ponto médio de dois pontos é \((z + w)/2\), e o deslocamento do ponto médio até qualquer um dos pontos tem módulo igual à metade da distância.

## O módulo de uma diferença

Com \(z = a + bi\) e \(w = c + di\), a diferença é \((a-c) + (b-d)i\) e o seu módulo é \(\sqrt{(a-c)^2 + (b-d)^2}\), que é a fórmula da distância no plano.

Entre \(1 + 2i\) e \(4 + 6i\): a diferença é \(3 + 4i\), e \(|3+4i| = \sqrt{9 + 16} = 5\). As coordenadas \((3,4)\) são os catetos de um triângulo retângulo cuja hipotenusa é a distância.

## Reconhecendo ternos

Quando as diferenças das coordenadas formam um terno pitagórico, a distância é um número inteiro e a aritmética é exata. Ternos como \((3,4,5)\), \((6,8,10)\), \((5,12,13)\) e suas trocas de sinal cobrem a maioria dos casos de livro didático.

As trocas de sinal não importam, porque o módulo eleva cada componente ao quadrado. Vale a pena afirmar isso explicitamente: \(|3 + 4i| = |3 - 4i| = |-3 - 4i| = 5\).
