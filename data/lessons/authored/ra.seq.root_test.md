# O teste da raiz

O teste da raiz decide a convergência de uma série pelo tamanho da raiz \(n\)-ésima de seus termos. É o mais preciso dos testes elementares quando os termos carregam uma \(n\)-ésima potência.

## Raízes dos termos

Para a série \(\sum n/2^n\), a raiz \(n\)-ésima do termo é \(n^{1/n}/2\). Como \(n^{1/n}\) tende a 1, as raízes tendem a \(1/2\). Cada termo, portanto, comporta-se como \((1/2)^n\) a longo prazo.

## A raiz limite

Seja \(L = \limsup |a_n|^{1/n}\). Se \(L < 1\) a série converge absolutamente. Se \(L > 1\) os termos não tendem a zero, logo a série diverge. Em \(L = 1\) o teste nada diz. A série harmônica tem raízes \(n^{-1/n}\) tendendo a 1, e ela diverge. A série \(\sum 1/n^2\) também tem raiz limite 1, e ela converge.

## Escolhendo um teste

As raízes convêm a termos elevados à \(n\)-ésima potência, como \(\sum (n/(2n+1))^n\), cuja raiz é \(1/(2 + 1/n)\) e tende a \(1/2\). As razões convêm a fatoriais, porque \(n!\) se cancela de forma limpa em \(a_{n+1}/a_n\). Quando uma raiz é exatamente 1, compare com uma \(p\)-série.

O teste da raiz lê o decaimento geométrico escondido em um termo, e a raiz limite é o número que esse decaimento produz.
