# Séries de Laurent

**Série de Laurent:** Para $f$ analítica em uma coroa circular $r<|z-z_0|<R$, a expansão $f(z)=\sum a_n(z-z_0)^n$ percorre todos os inteiros $n$, incluindo os negativos. A parte com potências negativas é a parte principal; seu coeficiente $a_{-1}$ é o resíduo.

## Exemplo resolvido: um sobre z é sua própria série de Laurent

Expanda $f(z)=1/z$ em 0:
1. Escreva $f(z)=z^{-1}$: uma única potência, já na forma de Laurent.
2. Leia os coeficientes: $a_{-1}=1$ e todos os outros $a_n=0$.
3. Separe as partes: parte principal $1/z$, parte regular 0.

Assim, um polo exibe parte principal finita: uma quantidade finita de potências negativas significa um polo, e a ordem do polo é o expoente negativo mais extremo presente.

## Exemplo resolvido: um sobre z ao quadrado tem resíduo zero

Expanda $f(z)=1/z^2$ em 0:
1. Escreva $f(z)=z^{-2}+0 \cdot z^{-1}$: a posição de $z^{-1}$ está vazia.
2. Leia o resíduo: $a_{-1}=0$.
3. Conclua $\oint_{|z|=1} dz/z^2=0$: sem termo $z^{-1}$, sem integral.

Assim, o resíduo é exatamente $a_{-1}$: integrar termo a termo elimina todas as potências, exceto $z^{-1}$.

## Exemplo resolvido: exponencial de um sobre z é essencial

Expanda $f(z)=e^{1/z}$ em 0:
1. Substitua $w=1/z$ em $e^w=1+w+w^2/2+\cdots$.
2. Obtenha $1+z^{-1}+z^{-2}/2+z^{-3}/6+\cdots$: as potências negativas nunca terminam.
3. Conclua que a singularidade é essencial, com $a_{-1}=1$.

Assim, parte principal infinita significa singularidade essencial: perto dela, $f$ assume quase todos os valores infinitas vezes, ao contrário dos polos, que simplesmente explodem.
