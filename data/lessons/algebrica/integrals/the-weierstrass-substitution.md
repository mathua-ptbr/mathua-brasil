> Conteúdo adaptado de [Algebrica](https://algebrica.org/the-weierstrass-substitution/), CC BY-NC 4.0

## A classe de integrais que queremos tratar

Muitas integrais que aparecem no cálculo elementar envolvem uma [função racional](<../rational-functions>) cuja variável é, ela própria, uma combinação de seno e cosseno. Expressões como:

\[\frac{1}{1 + \sin x} \qquad \frac{1}{5 - 3\cos x} \qquad \frac{1}{\sin x + \cos x}\]

compartilham uma estrutura comum. Numerador e denominador são [polinômios](<../polynomials/>) em \( \sin x \) e \( \cos x \). As técnicas padrão estudadas para [integrais trigonométricas](<../integral-of-trigonometric-functions/>), baseadas em identidades de redução de potência ou em separar um fator do restante, não fornecem uma receita uniforme para integrandos desse tipo, e manipulações ad hoc raramente levam a algum lugar. O que é necessário é uma única substituição que transforme toda expressão racional em \( \sin x \) e \( \cos x \) em uma função racional ordinária de uma nova variável, de modo que o problema de integração se reduza a um já dominado, a saber, a [integral de uma função racional](<../integral-of-rational-functions/>).

A substituição é construída sobre o arco metade \( x/2 \) e explora, em um único golpe, todas as identidades algébricas que conectam [tangente](<../tangent-and-cotangent/>), [seno e cosseno](<../sine-and-cosine/>).

## A substituição \( t = \tan(x/2) \)

Introduzimos a nova variável por meio da equação:

\[t = \tan\\!\left(\frac{x}{2}\right) \tag{1} \]

Por ora, restringimos o ângulo \( x \) ao [intervalo](<../intervals/>) aberto \( (-\pi, \pi) \), de modo que a função \( \tan(x/2) \) esteja bem definida e a aplicação \( x \mapsto t \) seja uma bijeção sobre a reta real. A variável original pode ser recuperada a partir da relação \( x = 2\arctan t \), e usaremos essa formulação inversa sempre que o resultado precisar ser expresso de volta em termos de \( x \).

Toda a força da substituição está no fato de que \( \sin x \), \( \cos x \) e a diferencial \( dx \) admitem uma expressão racional em forma fechada em \( t \). Para obter essas expressões, fazemos uso sistemático das identidades do arco duplo e da [identidade fundamental](<../pythagorean-identity/>) \( \sin^2 \theta + \cos^2 \theta = 1.\)

  * definição 1.  A substituição de Weierstrass introduz a nova variável \( t = \tan\\!\left(\frac{x}{2}\right) \), definida para \( x \in (-\pi, \pi) \), onde a aplicação \( x \mapsto t \) é uma bijeção sobre a reta real e a variável original é recuperada por meio de \( x = 2\arctan t \).


## Traduzindo seno, cosseno e a diferencial

Começamos pela [identidade do arco duplo](<../trigonometric-identities/>) para o seno:

\[\sin x = 2\sin\\!\left(\frac{x}{2}\right)\cos\\!\left(\frac{x}{2}\right) \]

Escrevendo o lado direito como \( 2\tan(x/2)\cos^2(x/2) \) e usando a identidade \( \cos^2(x/2) = 1/(1 + \tan^2(x/2)) \), o seno assume a forma:

\[\sin x = \frac{2t}{1 + t^2} \tag{2} \]

A identidade do arco duplo para o cosseno é \( \cos x = \cos^2(x/2) - \sin^2(x/2) \). Dividindo o numerador e o denominador (que é igual a 1 pela identidade fundamental) por \( \cos^2(x/2) \), chegamos a:

\[\cos x = \frac{1 - t^2}{1 + t^2} \tag{3} \]

Resta expressar a diferencial. Derivando a relação \( t = \tan(x/2) \) em relação a \( x \), obtemos:

\[\begin{aligned} \frac{dt}{dx} &= \frac{1}{2}\sec^2\\!\left(\frac{x}{2}\right) \\\\[6pt] &= \frac{1}{2}\left(1 + \tan^2\\!\left(\frac{x}{2}\right)\right) \\\\[6pt] &= \frac{1 + t^2}{2} \end{aligned} \]

Resolvendo para \( dx \), obtemos a terceira identidade fundamental:

\[dx = \frac{2}{1 + t^2}\, dt \tag{4} \]

As fórmulas \((2)\), \((3)\) e \((4)\) são as três chaves do método. Substituindo-as em qualquer expressão racional em \( \sin x \) e \( \cos x \), obtém-se uma expressão racional em \( t \), que pode então ser integrada pelas técnicas desenvolvidas para funções racionais: divisão de polinômios, decomposição em frações parciais e integração de blocos elementares.

> O fator \( 2/(1+t^2) \) introduzido pela diferencial é o mesmo que aparece na derivada de \( \arctan \). Isso não é acidental, pois a relação inversa entre \( t \) e \( x \) é precisamente \( x = 2\arctan t \). A presença de \( 1 + t^2 \) em todas as fórmulas reflete essa conexão subjacente.

  * teorema 2.  Sob a substituição \( t = \tan(x/2) \), as funções trigonométricas e a diferencial admitem as representações racionais \( \sin x = \frac{2t}{1+t^2} \), \( \cos x = \frac{1-t^2}{1+t^2} \) e \( dx = \frac{2}{1+t^2}\,dt \).


## Exemplo 1

Considere a integral

\[\int \frac{dx}{1 + \sin x} \]

Aplicando a substituição e usando a identidade \((2)\), o denominador torna-se:

\[\begin{aligned} 1 + \sin x &= 1 + \frac{2t}{1+t^2} \\\\[6pt] &= \frac{1 + t^2 + 2t}{1+t^2} \\\\[6pt] &= \frac{(1+t)^2}{1+t^2} \end{aligned} \]

Combinando essa expressão com a diferencial \((4)\), o integrando reduz-se a:

\[\begin{aligned} \frac{1}{1+\sin x}\, dx &= \frac{1+t^2}{(1+t)^2}\cdot\frac{2}{1+t^2}, dt \\\\[6pt] &= \frac{2}{(1+t)^2}\, dt \end{aligned} \]

O fator \( 1 + t^2 \) cancela-se exatamente, e resta a integral de uma função apenas de \( t \). A [primitiva](<../indefinite-integrals/>) é obtida imediatamente:

\[\int \frac{2}{(1+t)^2}\, dt = -\frac{2}{1+t} + c \]

Voltando à variável original por meio da identidade \( t = \tan(x/2) \), a resposta final é:

\[\int \frac{dx}{1 + \sin x} = -\frac{2}{1 + \tan(x/2)} + c \]

> O resultado pode ser verificado por derivação direta, que restaura o integrando original após um breve cálculo.

## Exemplo 2

Tratamos agora a integral:

\[\int \frac{dx}{5 - 3\cos x} \]

Usando a identidade \((3)\), o denominador assume a forma:

\[\begin{aligned} 5 - 3\cos x &= 5 - 3\cdot\frac{1 - t^2}{1+t^2} \\\\[6pt] &= \frac{5(1+t^2) - 3(1-t^2)}{1+t^2} \\\\[6pt] &= \frac{2 + 8t^2}{1+t^2} \\\\[6pt] &= \frac{2(1 + 4t^2)}{1+t^2} \end{aligned} \]

Combinando isso com a diferencial \((4)\), o integrando simplifica-se consideravelmente:

\[\begin{aligned} \frac{1}{5-3\cos x}\, dx &= \frac{1+t^2}{2(1+4t^2)}\cdot \frac{2}{1+t^2}\, dt \\\\[6pt] &= \frac{dt}{1 + 4t^2} \end{aligned} \]

O cancelamento de \( 1 + t^2 \) é, mais uma vez, o passo decisivo. A integral restante é uma forma padrão de arco-tangente, pois \( 1 + 4t^2 = 1 + (2t)^2 \). Fazendo \( u = 2t \), de modo que \( du = 2\, dt \), obtemos:

\[\begin{aligned} \int \frac{dt}{1 + 4t^2} &= \frac{1}{2}\int \frac{du}{1 + u^2} \\\\[6pt] &= \frac{1}{2}\arctan u + c \\\\[6pt] &= \frac{1}{2}\arctan(2t) + c \end{aligned} \]

Voltando à variável \( x \), a primitiva é:

\[\int \frac{dx}{5 - 3\cos x} = \frac{1}{2}\arctan\\!\bigl(2\tan(x/2)\bigr) + c \]

> Este exemplo ilustra o padrão típico: após a substituição, o integrando torna-se uma função racional em \( t \) que pode ser reduzida a uma soma de arco-tangentes e logaritmos, os blocos elementares da integração de funções racionais.

## Exemplo 3

Calculamos, por fim, a integral:

\[\int \frac{dx}{2 + \sin x} \]

Aplicando a substituição ao denominador, obtemos:

\[\begin{aligned} 2 + \sin x &= 2 + \frac{2t}{1+t^2} \\\\[6pt] &= \frac{2(1+t^2) + 2t}{1+t^2} \\\\[6pt] &= \frac{2(t^2 + t + 1)}{1+t^2} \end{aligned} \]

O integrando, portanto, torna-se:

\[\begin{aligned} \frac{1}{2+\sin x}\, dx &= \frac{1+t^2}{2(t^2+t+1)}\cdot\frac{2}{1+t^2}\, dt \\\\[6pt] &= \frac{dt}{t^2+t+1} \end{aligned} \]

Completamos o quadrado no denominador:

\[t^2 + t + 1 = \left(t + \frac{1}{2}\right)^2 + \frac{3}{4} \]

A integral pode agora ser escrita como:

\[\int \frac{dt}{\left(t+\frac{1}{2}\right)^2 + \frac{3}{4}} \]

que é da forma \( \int du/(u^2 + a^2) \) com \( u = t + 1/2 \) e \( a = \sqrt{3}/2 \). Usando a primitiva padrão para essa expressão, obtemos:

\[\int \frac{dt}{t^2+t+1} = \frac{2}{\sqrt{3}}\arctan\\!\left(\frac{2t+1}{\sqrt{3}}\right) + c \]

Substituindo de volta \( t = \tan(x/2) \), o resultado é:

\[\int \frac{dx}{2+\sin x} = \frac{2}{\sqrt{3}}\arctan\\!\left(\frac{2\tan(x/2)+1}{\sqrt{3}}\right) + c \]

> Os três exemplos cobrem o comportamento típico do método. Após a substituição, resta a integral de uma função racional em \( t \), e o resultado é invariavelmente uma combinação de funções racionais, arco-tangentes e logaritmos da nova variável, transpostos de volta ao final por meio da identidade \( t = \tan(x/2) \).

## Condições sobre o domínio

A substituição \( t = \tan(x/2) \) está definida para todo \( x \) tal que \( x/2 \neq \pi/2 + k\pi \), isto é, para todo \( x \notin \pi + 2\pi\mathbb{Z} \). A aplicação \( x \mapsto t \) é uma bijeção suave de cada intervalo aberto \( ((2k-1)\pi, (2k+1)\pi) \) sobre toda a reta real. Ao lidar com uma [integral indefinida](<../indefinite-integrals>), as fórmulas obtidas acima são válidas em cada um desses intervalos, e a constante de integração pode assumir valores diferentes em intervalos diferentes.

A situação é mais delicada para uma integral definida cujos extremos pertencem a intervalos fundamentais diferentes. Nesse caso, a substituição deve ser aplicada separadamente a cada parte do [domínio](<../determining-the-domain-of-a-function/>) de integração sobre a qual ela é regular, e as contribuições devem ser reunidas ao final. Uma aplicação mecânica direta da substituição através de um ponto da forma \( x = (2k+1)\pi \) leva a resultados incorretos, pois a substituição sequer está definida ali.

> Uma segunda fonte de cautela é a orientação. A aplicação \( x = 2\arctan t \) envia a reta real ao intervalo \( (-\pi, \pi) \), o que significa que qualquer primitiva expressa por meio de \( \arctan(\cdots\tan(x/2)\cdots) \) é contínua em cada intervalo aberto, mas apresenta saltos de \( 2\pi \) nos pontos \( x = (2k+1)\pi \). A constante de integração deve ser redefinida em cada intervalo se for exigida uma primitiva globalmente contínua.

## Quando preferir outras técnicas

A substituição de Weierstrass sempre funciona em integrandos racionais em seno e cosseno, mas nem sempre é o caminho mais eficiente. Quando o integrando contém apenas potências pares de \( \sin x \) e \( \cos x \), ou quando pode ser reorganizado por meio das identidades \( \sin^2 x = (1 - \cos 2x)/2 \) e \( \cos^2 x = (1 + \cos 2x)/2 \), a substituição do arco metade introduz complicações algébricas desnecessárias. De modo semelhante, se o integrando tem a forma \( R(\sin x)\cos x \) ou \( R(\cos x)\sin x \), as substituições diretas \( u = \sin x \) ou \( u = \cos x \) são bem mais rápidas, pois evitam completamente a racionalização.

Uma diretriz útil é, portanto, a seguinte. Se o integrando é uma verdadeira função racional de \( \sin x \) e \( \cos x \), sem simplificação óbvia por meio de [identidades trigonométricas](<../trigonometric-identities/>) ou substituições diretas, a substituição de Weierstrass é a ferramenta apropriada. Nos outros casos, as técnicas mais simples produzem cálculos mais curtos e mais limpos.

## Fluxograma

  * `Integral a resolver`
    * **SE** o integrando é uma função racional de \( \sin x \) e \( \cos x \)
      * _aplique a substituição de Weierstrass_ \[t = \tan\left(\frac{x}{2}\right) \]
      * _reescreva as funções trigonométricas_ \[\sin x = \frac{2t}{1+t^2} \qquad \cos x = \frac{1-t^2}{1+t^2} \]
      * _reescreva a diferencial_ \[dx = \frac{2}{1+t^2}\,dt \]
      * _transforme a integral em uma função racional de \( t \)_ simplifique a expressão algébrica resultante
      *  _integre usando técnicas de funções racionais_ aplique divisão de polinômios, frações parciais ou formas padrão de arco-tangente
      * **SE** a integral é indefinida
        *  _substitua de volta_ troque \( t \) por \( \tan(x/2) \)
      * `SENÃO`
        *  _atualize os limites de integração_ converta os extremos em valores de \( t \)
        * _calcule e pare_
    * `SENÃO`
      *  _prefira métodos mais simples primeiro_ use identidades trigonométricas ou substituições diretas quando possível


Técnica

A estrutura do verbete é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.
