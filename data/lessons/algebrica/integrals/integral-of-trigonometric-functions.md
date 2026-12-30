> Conteúdo adaptado de [Algebrica](https://algebrica.org/integral-of-trigonometric-functions/), CC BY-NC 4.0

## Introdução

Nas páginas individuais de [funções](<../functions/>), como as de [seno](<../sine-function/>), [cosseno](<../cosine-function/>), [tangente](<../tangent-function/>) e [cotangente](<../cotangent-function/>), as primitivas correspondentes são apresentadas junto com as demais propriedades que as definem. Essas integrais são simples de calcular e vale a pena tê-las em mente, pois aparecem constantemente na resolução de problemas. A lista abaixo reúne as primitivas de todas as principais funções trigonométricas, oferecendo uma visão geral imediata dos resultados essenciais. As seis últimas entradas registram as integrais [hiperbólicas](<../?s=hyperbolic+functions>) correspondentes, incluídas aqui por completude, pois decorrem das mesmas técnicas e costumam ser necessárias junto com suas contrapartes circulares.

  * \[\text{1. } \quad \int \sin x\,dx = -\cos x + c\]

  * \[\text{2. } \quad \int \cos x\,dx = \sin x + c\]

  * \[\text{3. } \quad \int \tan x\,dx = -\ln|\cos x| + c\]

  * \[\text{4. } \quad \int \cot x\,dx = \ln|\sin x| + c\]

  * \[\text{5. } \quad \int \sec x\,dx = \ln|\sec x + \tan x| + c\]

  * \[\text{6. } \quad \int \csc x\,dx = \ln|\csc x - \cot x| + c\]

  * \[\text{7. } \quad \int \sinh x\,dx = \cosh x + c\]

  * \[\text{8. } \quad \int \cosh x\,dx = \sinh x + c\]

  * \[\text{9. } \quad \int \tanh x\,dx = \ln|\cosh x| + c\]

  * \[\text{10. } \quad \int \coth x\,dx = \ln|\sinh x| + c\]

  * \[\text{11. } \quad \int \operatorname{sech} x\,dx = 2\,\arctan\\!\left(\tanh\frac{x}{2}\right) + c\]

  * \[\text{12. } \quad \int \operatorname{csch} x\,dx = \ln\left|\tanh\frac{x}{2}\right| + c\]


> Aqui \(c\) denota a constante de integração, incluída para representar toda a família de primitivas associada a uma [integral indefinida](<../indefinite-integrals/>). Cada valor de \(c\) corresponde a uma primitiva diferente, e todas compartilham a mesma derivada.

## Integrais de potências trigonométricas com \(n\) par

Um caso frequente em que a primitiva não é imediatamente acessível ocorre quando o seno ou o cosseno aparece elevado a uma potência inteira, a saber:

\[\int \sin^{n} x\,dx\] \[\int \cos^{n} x\,dx\]

Quando o expoente \(n\) é par, a integral é simplificada reescrevendo os termos trigonométricos ao quadrado por meio das identidades de redução de potência:

\[\sin^{2} x = \frac{1 - \cos 2x}{2}\] \[\cos^{2} x = \frac{1 + \cos 2x}{2}\]

Essas identidades reduzem a potência da função e tornam a integral acessível. Elas decorrem diretamente de duas relações padrão. Partindo da [identidade fundamental](<../pythagorean-identity/>):

\[\sin^{2}x + \cos^{2}x = 1 \]

e combinando-a com a [fórmula do arco duplo](<../trigonometric-identities/>):

\[\cos 2x = \cos^{2}x - \sin^{2}x \]

podemos expressar \(\cos 2x\) inteiramente em termos de \(\cos^{2}x\) ou de \(\sin^{2}x\).

Substituindo \(\sin^{2}x\) por \(1 - \cos^{2}x\), obtemos:

\[\cos 2x = \cos^{2}x - (1 - \cos^{2}x) = 2\cos^{2}x - 1 \]

Resolvendo essa expressão para \(\cos^{2}x\), obtemos:

\[\cos^{2}x = \frac{1 + \cos 2x}{2} \]

Um argumento semelhante vale para \(\sin^{2}x\). Substituindo \(\cos^{2}x = 1 - \sin^{2}x\) na fórmula do arco duplo, obtemos:

\[\cos 2x = (1 - \sin^{2}x) - \sin^{2}x = 1 - 2\sin^{2}x \]

Resolvendo para \(\sin^{2}x\), obtemos:

\[\sin^{2}x = \frac{1 - \cos 2x}{2} \]

  * definição 1.  As identidades \( \sin^{2} x = \frac{1 - \cos 2x}{2} \) e \( \cos^{2} x = \frac{1 + \cos 2x}{2} \), que expressam um seno ou cosseno ao quadrado em termos do cosseno do arco duplo. Elas reduzem o expoente de uma potência trigonométrica em um grau ao custo de dobrar o argumento, e decorrem da identidade fundamental combinada com a fórmula do arco duplo para o cosseno.


## Exemplo 1

Como ilustração do método, consideremos a seguinte integral:

\[\int 2\cos^{4}x\,dx \]

Para lidar com a quarta potência do cosseno, começamos recordando a identidade de redução de potência:

\[\cos^{2}x = \frac{1+\cos 2x}{2} \]

Aplicando essa identidade, podemos reescrever a expressão de uma forma mais manejável:

\[\begin{aligned} \cos^{4}x & = \left(\frac{1+\cos 2x}{2}\right)^{2} \\\\[6pt] &= \frac{1}{4}\left(1 + 2\cos 2x + \cos^{2} 2x\right) \end{aligned} \]

Neste ponto, ainda resta uma potência de cosseno. Reduzimo-la usando a identidade:

\[\cos^{2} 2x = \frac{1+\cos 4x}{2} \]

Substituindo essa expressão no resultado anterior, obtemos:

\[\begin{aligned} \cos^{4}x & = \frac{1}{4}\left(1 + 2\cos 2x + \frac{1+\cos 4x}{2}\right) \\\\[6pt] &= \frac{1}{4}\left(\frac{3}{2} + 2\cos 2x + \frac{1}{2}\cos 4x\right) \\\\[6pt] &= \frac{3}{8} + \frac{1}{2}\cos 2x + \frac{1}{8}\cos 4x \end{aligned} \]

Multiplicando por 2, como exige a integral original, obtemos a forma simplificada:

\[2\cos^{4}x = \frac{3}{4} + \cos 2x + \frac{1}{4}\cos 4x \]

Integrando cada termo separadamente, obtemos:

\[\int 2\cos^{4}x\,dx = \frac{3}{4}x + \frac{1}{2}\sin 2x + \frac{1}{16}\sin 4x + c \]

> A quarta potência foi, portanto, reduzida a uma soma de termos elementares, cada um integrável de imediato, o que é a vantagem central da abordagem de redução de potência quando o expoente é par.

## Integrais de potências trigonométricas com \(n\) ímpar

Quando o expoente \(n\) é ímpar, o método torna-se mais direto. Separamos um fator da função cuja potência é ímpar e reescrevemos a potência par restante usando a identidade fundamental. Escrevendo \(n = 2k + 1\), para o seno obtemos:

\[\begin{aligned} \int \sin^{n} x\,dx &= \int \sin x\,(\sin^{2}x)^{k}\,dx \\\\[6pt] &= \int \sin x\,(1 - \cos^{2}x)^{k}\,dx \end{aligned} \]

A [substituição](<../integration-by-substitution/>):

\[u = \cos x \] \[du = -\sin x\,dx \]

transforma a integral em um [polinômio](<../polynomials/>) em \(u\), que pode então ser integrado sem dificuldade. O procedimento para uma potência ímpar do cosseno é inteiramente análogo: extrai-se um único fator \(\cos x\) e reescreve-se a potência par restante usando

\[\cos^{2}x = 1 - \sin^{2}x \]

o que leva à substituição \(u = \sin x\). Em ambos os casos, isolar um fator reduz a integral a uma forma polinomial.

  * definição 2.  Uma técnica para integrar uma potência ímpar \( \int \sin^{n} x \, dx \) ou \( \int \cos^{n} x \, dx \) com \( n = 2k + 1 \). Um fator da função é destacado e a potência par restante é reescrita por meio da identidade fundamental, de modo que \( \sin^{n} x = \sin x \,(1 - \cos^{2} x)^{k} \) ou \( \cos^{n} x = \cos x \,(1 - \sin^{2} x)^{k} \). A substituição \( u = \cos x \) ou \( u = \sin x \) transforma então a integral em um polinômio em \( u \).


## Exemplo 2

Consideremos a seguinte integral:

\[\int \cos^{5}x \, dx\]

O expoente é ímpar, então a estratégia é isolar um fator do cosseno e reescrever a [potência](<../powers/>) par restante usando a identidade fundamental. Escrevemos:

\[\int \cos^{5}x \, dx = \int \cos^{4}x \cdot \cos x \, dx\]

O fator \(\cos^{4}x\) é uma potência par, então podemos expressá-lo em termos de \(\sin^{2}x\):

\[\cos^{4}x = (\cos^{2}x)^{2} = (1 - \sin^{2}x)^{2}\]

A integral torna-se:

\[\int (1 - \sin^{2}x)^{2} \cdot \cos x \, dx\]

Neste ponto, o fator \(\cos x \, dx\) é exatamente o diferencial de \(\sin x\), então fazemos:

\[u = \sin x \qquad du = \cos x \, dx\]

e a integral se transforma em um [polinômio](<../polynomials/>) em \(u\):

\[\int (1 - u^{2})^{2} \, du\]

Expandindo o quadrado, obtemos:

\[\int (1 - 2u^{2} + u^{4}) \, du\]

Cada termo integra-se imediatamente:

\[u - \frac{2}{3}u^{3} + \frac{1}{5}u^{5} + c\]

Substituindo de volta \(u = \sin x\), temos:

\[\sin x - \frac{2}{3}\sin^{3}x + \frac{1}{5}\sin^{5}x + c\]

> A substituição resolveu a integral de forma limpa porque o fator isolado \(\cos x\) era precisamente a derivada de \(u = \sin x\). Reconhecer esse padrão é o que reduz o caso de expoente ímpar a uma integração polinomial de rotina.

## Potências mistas de seno e cosseno

Uma situação mais geral surge quando seno e cosseno aparecem juntos, em integrais da forma:

\[\int \sin^{m} x \cos^{n} x\,dx\]

A estratégia depende da paridade dos expoentes e combina os dois métodos já desenvolvidos. Se ao menos um dos expoentes for ímpar, a técnica da potência ímpar se aplica diretamente. Suponhamos que \(n\) seja ímpar. Isolamos um fator de \(\cos x\), convertemos a potência par restante do cosseno em seno por meio de \(\cos^{2}x = 1 - \sin^{2}x\) e usamos a substituição \(u = \sin x\). Se, em vez disso, \(m\) for ímpar, o procedimento simétrico isola um fator de \(\sin x\) e substitui \(u = \cos x\). Quando ambos os expoentes são ímpares, qualquer uma das escolhas funciona.

Se tanto \(m\) quanto \(n\) forem pares, nenhum fator pode ser separado para servir como diferencial. Nesse caso, as identidades de redução de potência são aplicadas a cada termo ao quadrado:

\[\sin^{2} x = \frac{1 - \cos 2x}{2}\] \[\cos^{2} x = \frac{1 + \cos 2x}{2}\]

A identidade \(\sin x \cos x = \tfrac{1}{2}\sin 2x\) também é frequentemente útil, pois reduz o grau combinado em um único passo. A aplicação repetida reduz o integrando a uma soma de termos da forma \(\cos kx\), cada um dos quais integra imediatamente, exatamente como no Exemplo 1.

  * definição 3.  Uma estratégia para integrais da forma \( \int \sin^{m} x \cos^{n} x \, dx \), escolhida de acordo com a paridade dos expoentes. Se ao menos um expoente for ímpar, um fator dessa função é destacado e a potência par restante é convertida por meio de \( \sin^{2} x + \cos^{2} x = 1 \), levando a uma substituição que produz um integrando polinomial. Se ambos os expoentes forem pares, as identidades de redução de potência, juntamente com \( \sin x \cos x = \frac{1}{2} \sin 2x \), são aplicadas repetidamente até que o integrando se torne uma soma de termos da forma \( \cos kx \).


## Exemplo 3

Consideremos a seguinte integral:

\[\int \sin^{2} x \cos^{3} x \, dx\]

O expoente do cosseno é ímpar, então isolamos um fator de \(\cos x\) e reescrevemos a potência par restante em termos do seno:

\[\int \sin^{2} x \cos^{3} x \, dx = \int \sin^{2} x \cdot \cos^{2} x \cdot \cos x \, dx\]

Usando \(\cos^{2}x = 1 - \sin^{2}x\), a integral torna-se:

\[\int \sin^{2} x \,(1 - \sin^{2}x) \cdot \cos x \, dx\]

O fator \(\cos x \, dx\) é o diferencial de \(\sin x\), então fazemos:

\[u = \sin x \qquad du = \cos x \, dx\]

e a integral se transforma em um [polinômio](<../polynomials/>) em \(u\):

\[\int u^{2}\,(1 - u^{2}) \, du = \int (u^{2} - u^{4}) \, du\]

Cada termo integra-se imediatamente:

\[\frac{1}{3}u^{3} - \frac{1}{5}u^{5} + c\]

Substituindo de volta \(u = \sin x\), temos:

\[\frac{1}{3}\sin^{3}x - \frac{1}{5}\sin^{5}x + c\]

A presença de uma segunda função elevada a uma potência não alterou o método: desde que um fator com expoente ímpar possa ser destacado, a integral se reduz a um polinômio na função complementar.

## Recíprocos do seno e do cosseno

Outros casos frequentemente encontrados envolvem as integrais dos recíprocos do seno e do cosseno. Embora essas expressões pareçam menos diretas à primeira vista, ambas decorrem do mesmo artifício algébrico. Para a secante, o integrando é multiplicado por uma fração igual a 1:

\[\begin{aligned} \int \sec x\,dx &= \int \sec x \cdot \frac{\sec x + \tan x}{\sec x + \tan x}\,dx \\\\[6pt] &= \int \frac{\sec^{2}x + \sec x\tan x}{\sec x + \tan x}\,dx \end{aligned} \]

O numerador agora é exatamente a derivada do denominador, pois:

\[\frac{d}{dx}(\sec x + \tan x) = \sec x\tan x + \sec^{2}x \]

A integral tem, portanto, a forma \(\int \frac{f'(x)}{f(x)}\,dx\), que integra diretamente para \(\ln|f(x)|\). Obtemos:

\[\int \frac{1}{\cos x}\,dx = \int \sec x\,dx = \ln|\sec x + \tan x| + c \]

A mesma estrutura se aplica à cossecante. Multiplicando o integrando por \(\frac{\csc x - \cot x}{\csc x - \cot x}\), obtemos:

\[\begin{aligned} \int \csc x\,dx &= \int \csc x \cdot \frac{\csc x - \cot x}{\csc x - \cot x}\,dx \\\\[6pt] &= \int \frac{\csc^{2}x - \csc x\cot x}{\csc x - \cot x}\,dx \end{aligned} \]

Mais uma vez, o numerador é a derivada do denominador, pois:

\[\frac{d}{dx}(\csc x - \cot x) = -\csc x\cot x + \csc^{2}x \]

de modo que a integral de \(\csc x\) resulta em:

\[\int \frac{1}{\sin x}\,dx = \int \csc x\,dx = \ln|\csc x - \cot x| + c \]

Em ambos os casos o resultado é [logarítmico](<../logarithms/>), e o sinal dentro do [valor absoluto](<../absolute-value/>) é facilmente confundido. As duas formas são melhor memorizadas juntas: \(\sec x + \tan x\) para o recíproco do cosseno, \(\csc x - \cot x\) para o recíproco do seno.

  * teorema 4.  Os recíprocos do cosseno e do seno integram-se como \( \int \sec x \, dx = \ln|\sec x + \tan x| + c \) e \( \int \csc x \, dx = \ln|\csc x - \cot x| + c \). Cada resultado é obtido multiplicando o integrando por uma fração igual a 1, escolhida de modo que o numerador se torne a derivada do denominador, o que reduz a integral à forma logarítmica \( \int \frac{f'(x)}{f(x)} \, dx = \ln|f(x)| + c \).


## Fluxograma

  * `Integral a resolver`
    * **SE** o integrando é uma única função trigonométrica ou hiperbólica
      *  _integrar diretamente_ aplique a fórmula padrão correspondente da lista-resumo
    * `SENÃO SE` o integrando é uma única potência \( \sin^{n} x \) ou \( \cos^{n} x \)
      * **SE** o expoente \( n \) é par
        *  _aplicar as identidades de redução de potência_ reescreva cada termo ao quadrado usando \[\begin{align*} \sin^{2} x &= \frac{1 - \cos 2x}{2} \\\\[3pt] \cos^{2} x &= \frac{1 + \cos 2x}{2} \end{align*}\]
        * _repetir até que não reste nenhuma potência par_ um termo ao quadrado residual é reduzido novamente, dobrando o ângulo a cada vez
        *  _integrar termo a termo_ o integrando agora é uma soma de expressões da forma \( \cos kx \)
      * `SENÃO` o expoente \( n \) é ímpar
        *  _destacar um fator da função_ escreva \( \sin^{n} x = \sin x ,(\sin^{2} x)^{k} \) ou a forma análoga para o cosseno
        *  _converter a potência par restante_ use \( \sin^{2} x + \cos^{2} x = 1 \) para expressá-la por meio da função complementar
        *  _substituir_ faça \( u = \cos x \) ou \( u = \sin x \), de modo que o diferencial corresponda ao fator destacado
        *  _integrar o polinômio em \( u \) e substituir de volta_
    * `SENÃO SE` o integrando tem a forma \( \sin^{m} x \cos^{n} x \)
      * **SE** ao menos um expoente é ímpar
        *  _destacar um fator da função de potência ímpar_ converta a potência par restante por meio da identidade fundamental
        *  _substituir pela função complementar_ \( u = \sin x \) quando o cosseno tem a potência ímpar, \( u = \cos x \) caso contrário
        *  _integrar o polinômio em \( u \) e substituir de volta_
      * `SENÃO` ambos os expoentes são pares
        *  _aplicar as identidades de redução de potência a cada termo ao quadrado_ a identidade \( \sin x \cos x = \frac{1}{2}\sin 2x \) frequentemente encurta o trabalho
        *  _integrar termo a termo_ o integrando se reduz a uma soma de expressões da forma \( \cos kx \)
    * `SENÃO SE` o integrando é \( \sec x \) ou \( \csc x \)
      * _multiplicar por uma fração igual a_ 1 use \( \frac{\sec x + \tan x}{\sec x + \tan x} \) para a secante, \( \frac{\csc x - \cot x}{\csc x - \cot x} \) para a cossecante
      *  _reconhecer a forma logarítmica_ o numerador é a derivada do denominador, então a integral é \( \int \frac{f'(x)}{f(x)},dx = \ln|f(x)| + c \)
    * `SENÃO`
      *  _simplificar o integrando primeiro_ expanda, fatore ou aplique identidades trigonométricas para chegar a um dos casos acima
      *  _recomeçar_


Técnica

A estrutura da entrada é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Avançado

1

Requer

0

Habilita

Os conceitos a seguir, [Integrais Indefinidas](https://algebrica.org/indefinite-integrals/), são exigidos como pré-requisitos para esta entrada.
