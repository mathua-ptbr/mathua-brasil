# Derivadas de ordem superior do seno e do cosseno

Derivar o seno ou o cosseno repetidamente retorna à função inicial após quatro passos, então toda derivada de ordem superior é uma entre quatro funções.

## O ciclo de quatro passos

O ciclo para \(f(x) = \sin x\) é \(f' = \cos x\), \(f'' = -\sin x\), \(f''' = -\cos x\) e
\(f'''' = \sin x\). Como 100 é divisível por 4, a centésima derivada de \(\sin x\) é
\(\sin x\) novamente. A centésima primeira é \(\cos x\). O cosseno entra no mesmo ciclo um passo
à frente, então sua centésima derivada também é \(\cos x\). O padrão se repete indefinidamente.

## Derivadas de um ângulo com escala

Um ângulo com escala faz surgir um fator a cada passo. Para \(y = \cos 2x\) as derivadas são
\(-2\sin 2x\), \(-4\cos 2x\), \(8\sin 2x\) e \(16\cos 2x\). O coeficiente após \(n\) passos
tem módulo \(2^{n}\), com o sinal vindo do ciclo, então a décima derivada é
\(-1024\cos 2x\). Em \(x = 0\) seu valor é -1024. Uma escala modesta se acumula rapidamente, enquanto o
sinal alterna à medida que avança.

## O padrão em zero

Calculadas em zero, as derivadas do seno alternam entre 0 e \(\pm 1\): 0, 1, 0, -1 e
de novo. A sétima derivada de \(\sin x\) em 0 é, portanto, -1, porque 7 deixa
resto 3 e a terceira derivada é \(-\cos x\). O cosseno começa em 1, então sua sexta
derivada em 0 é -1.

O resto da divisão por 4 seleciona a função; o valor em zero define o sinal.
