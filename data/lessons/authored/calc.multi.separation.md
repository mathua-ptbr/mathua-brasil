# Separação de variáveis

A separação de variáveis transforma uma equação diferencial parcial em equações ordinárias ao supor uma solução em forma de produto.

## Separando as variáveis

Escreva \(u(t,x)=T(t)X(x)\) para \(u_{t}=u_{xx}\), o que dá \(T'X=TX''\) na substituição.

Dividir por \(TX\) coloca cada variável em seu próprio lado, de modo que ambos os lados são iguais a uma constante, escrita \(-\lambda\). O resultado é \(T'=-\lambda T\) e \(X''=-\lambda X\). O sinal da constante decide se os fatores oscilam ou decaem.

Para \(\lambda=4\) o fator temporal é \(e^{-4t}\), que cai para 0,5 em \(t=(\ln 2)/4\), aproximadamente 0,1733.

## Condições de contorno

Os valores nas extremidades de \(u\) tornam-se condições sobre \(X\), então no intervalo de 0 a \(\pi\) precisamos de \(X(0)=X(\pi)=0\).

Apenas valores especiais de \(\lambda\) permitem uma solução não nula. Eles são os quadrados \(n^{2}\). As funções correspondentes são \(\sin nx\).

Os três primeiros são 1, 4 e 9, com funções \(\sin x\), \(\sin 2x\) e \(\sin 3x\).

## As soluções separadas

Cada par dá uma solução \(e^{-n^{2}t}\sin nx\). Qualquer soma delas resolve a equação.

Tome o termo com \(n=1\) e coeficiente 3. Em \(t=\ln 2\) a exponencial é 0,5. Em \(x=\pi/2\) o seno é 1, então o valor é 1,5.

A separação fornece os blocos de construção. Uma série de Fourier escolhe a mistura. O primeiro termo decai mais lentamente, então domina depois de um tempo.
