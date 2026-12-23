> Conteúdo adaptado de [Algebrica](https://algebrica.org/irrational-equations/), CC BY-NC 4.0

Conceito

A estrutura do verbete é mostrada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Fácil

4

Requer

0

Habilita

Os conceitos a seguir, [Equações](https://algebrica.org/equations/), [Potências](https://algebrica.org/powers/), [Radicais](https://algebrica.org/radicals/), [Sistemas de Inequações](https://algebrica.org/systems-of-inequalities/), são exigidos como pré-requisitos para este verbete.

## Definição de equações irracionais

Equações irracionais, também conhecidas como equações com radicais, são [equações](<../equations/>) nas quais a incógnita \(x\) aparece dentro de um [radical](<../radicals/>) ou é representada por um [expoente](<../powers/>) fracionário. Essas equações formam uma classe distinta de problemas que não podem ser tratados apenas por meio de manipulações algébricas padrão. A inclusão de raízes e expoentes não inteiros impõe restrições adicionais aos valores admissíveis de \(x\), tornando a [análise do domínio](<../determining-the-domain-of-a-function/>) um passo preliminar essencial antes de resolver a equação.


Uma equação irracional é definida como uma equação da forma \( F(x) = 0 \) na qual pelo menos um termo contém uma potência fracionária de uma função, especificamente uma potência com denominador maior que um no expoente. De modo equivalente, essas equações incluem expressões com radicais. Mais precisamente, o termo que as define assume a forma:

\[f(x)^{\frac{p}{q}} \quad \text{com } q > 1 \]

Na notação com radicais, podemos expressá-las como:

\[\sqrt[q]{\,f(x)} \]

Formas típicas incluem expressões em que um [polinômio](<../polynomials/>) é colocado sob uma raiz de índice \(n\) ou é elevado a uma potência recíproca:

\[\sqrt[n]{\,f(x)\,} = g(x)\]\[f(x)^{\,\frac{1}{n}} = g(x) \]

em que \(f(x)\) e \(g(x)\) são [polinômios](<../polynomials>) de grau arbitrário com [coeficientes reais](<../types-of-numbers>).

###### Resolver tais equações geralmente envolve eliminar o radical elevando ambos os lados à potência apropriada. Esse processo pode introduzir soluções estranhas; portanto, cada solução candidata deve ser verificada em relação às restrições de domínio determinadas pela expressão original com radical.

## Formas gerais de equações irracionais

  * \[\text{1. } \quad \sqrt[n]{\,f(x)\,} = g(x) \]

  * \[\text{2. } \quad \sqrt[n]{\,f(x)\,} = k\]

  * \[\text{3. } \quad f(x)^{1/n} = g(x)\]


##### Essas condições destacam o que torna as equações irracionais únicas. As raízes estabelecem [limites](<../limits/>) claros para o [domínio](<../determining-the-domain-of-a-function/>) e, após eliminar os radicais, é preciso verificar as soluções. Os passos algébricos podem fornecer respostas possíveis, mas cada uma deve ser verificada com cuidado.

## Como resolver equações irracionais

Ao lidar com equações irracionais, a estratégia usada para resolvê-las depende fortemente da estrutura do radical e da posição da incógnita na expressão. No entanto, apesar dessas variações, a abordagem geral segue alguns passos essenciais que orientam o processo de resolução. As etapas principais podem ser resumidas da seguinte forma:

  * Determine o [domínio](<../determining-the-domain-of-a-function/>) considerando se o índice das raízes é par ou ímpar e imponha as condições relevantes discutidas acima.

  * Elimine as raízes elevando ambos os lados da equação à potência apropriada.

  * Faça os cálculos necessários e determine as soluções. Verifique sua admissibilidade conferindo se pertencem ao domínio de existência original e satisfazem a equação inicial.


## Um olhar mais atento às formas gerais

As equações irracionais podem aparecer em vários padrões estruturais, e reconhecer esses padrões é essencial para entender como abordar sua resolução. Nesse contexto, a posição da variável dentro de um radical e o valor do índice do radical desempenham um papel central, pois determinam tanto o domínio de definição quanto o tipo de manipulação algébrica que pode ser aplicada.


Um primeiro caso, muito comum, é o das equações irracionais em que o índice \(n\) da raiz é par. Essas equações têm a forma geral:

\[\sqrt[\large{n}]{\,f(x)\,} = g(x) \quad n \in 2\mathbb{Z} \]

em que \(2\mathbb{Z}\) denota o conjunto dos [inteiros](<../integers/>) pares. Como uma raiz de índice par só é definida para radicandos não negativos, é preciso impor condições específicas de existência antes de tentar resolver a equação.

  * Imponha o domínio:\(f(x) \ge 0\) e \((g(x) \ge 0.\)
  * Elimine o radical: eleve ambos os lados à potência \(n\).
  * Resolva a equação algébrica resultante.
  * Verifique cada solução na equação original.
  * Mantenha apenas os valores que satisfazem todas as condições de domínio.


##### Nesse caso, também é preciso verificar que \(g(x) \ge 0\), pois uma raiz de índice par só pode produzir valores reais não negativos e não pode ser igual a uma quantidade negativa.


Quando a equação tem a forma

\[\sqrt[\large{n}]{\,f(x)\,} = k \]

e \(k\) é um número real não negativo, o domínio de existência para a incógnita \(x\) é dado pelos valores da variável que satisfazem:

\[f(x) \ge 0 \]

Somente para esses valores a expressão sob o radical está bem definida. Para resolver a equação, siga estes passos essenciais:

  * Imponha a condição de domínio: garanta que \(f(x) \ge 0\).
  * Elimine o radical elevando ambos os lados à potência \(n\).
  * Resolva a equação algébrica resultante.
  * Verifique cada solução candidata na equação original.
  * Mantenha apenas os valores que satisfazem o domínio e a igualdade original.


Se, em vez disso, a equação tiver a forma:

\[\sqrt[\large{n}]{\,f(x)\,} = k \]

com \(k\) um número real negativo, então a equação não tem solução. Um radical de índice par não pode resultar em um valor negativo, de modo que a igualdade não pode ser satisfeita para nenhum valor real da variável.


Uma situação mais geral surge quando a equação é escrita como:

\[\sqrt[\large{n}]{\,f(x)\,} = g(x) \]

em que \(g(x)\) é uma função racional. Nesse caso, determinar o domínio de existência exige analisar ambos os lados da equação. Os valores permitidos de \( x \) são aqueles que satisfazem o seguinte [sistema de inequações](<../systems-of-inequalities/>) que define o domínio:

\[\begin{cases} f(x) \ge 0 \\\\[2ex] g(x) \ge 0 \\\\[2ex] \end{cases} \]

Depois de estabelecer as condições de domínio, a equação pode ser transformada elevando ambos os lados à potência \( n \), o que resulta na seguinte equação algébrica equivalente:

\[f(x) = \bigl(g(x)\bigr)^n \]

Dadas essas condições, o radical está bem definido, a igualdade tem significado e a equação resultante após eliminar o radical permanece consistente com a expressão original.


Se a equação for escrita na forma:

\[f(x)^{1/n} = g(x) \quad n \in 2\mathbb{Z} \]

e a expressão \(g(x)\) assumir valores negativos para algum \(x\) real, então a equação não pode ter solução nesses pontos. Quando o índice \(n\) é par, a expressão \(f(x)^{1/n}\) representa uma raiz de índice par, que só pode produzir números reais não negativos. Como resultado, a igualdade não pode ser satisfeita sempre que \(g(x) < 0,\) pois uma raiz de índice par não pode retornar um valor negativo. Em outras palavras, a equação

\[f(x)^{1/n} = g(x) \]

não tem solução para nenhum \(x\) tal que \(g(x) < 0.\) Soluções possíveis podem existir apenas onde \(g(x) \ge 0,\) e estas também devem satisfazer a condição de que o radicando esteja definido, isto é, \(f(x) \ge 0.\)

## Distinção entre equações irracionais e racionais

A diferença entre equações irracionais e [equações racionais](<../rational-equations/>) depende da maneira como a variável \(x\) aparece na expressão algébrica. As equações racionais são construídas a partir de razões de polinômios, o que significa que a incógnita ocorre apenas no numerador ou no denominador de uma fração cujos componentes são expressões polinomiais. Um exemplo é

\[\frac{2x}{2x - 1} \]

que permanece inteiramente dentro do quadro das expressões racionais.

As equações irracionais, por outro lado, caracterizam-se pela presença da variável dentro de uma raiz ou elevada a um expoente fracionário. Essas equações envolvem a notação com [radicais](<../radicals/>), frequentemente com um índice explícito que define a ordem da raiz, e sua estrutura introduz restrições de domínio que devem ser consideradas antes de tentar uma solução. Um exemplo típico é:

\[\frac{2x}{\sqrt{2x - 1}} \]

em que a raiz quadrada torna a equação irracional.

Reconhecer se uma equação é racional ou irracional é um primeiro passo essencial, pois cada classe exige técnicas de resolução diferentes e traz consigo seu próprio conjunto de restrições algébricas.

## Raízes com índices ímpares

Quando o índice \(n\) de um radical é um inteiro ímpar, o comportamento da equação torna-se particularmente administrável. Diferentemente das raízes de índice par, que impõem restrições ao radicando, uma raiz de índice ímpar pode ser calculada para qualquer entrada real. Isso significa que a expressão permanece significativa em toda a reta real, sem a necessidade de introduzir condições que limitem o domínio da variável. Na prática, a possibilidade de extrair a raiz de um número negativo simplifica bastante a estrutura geral da equação.

Do ponto de vista matemático, se \(n = 2k + 1\) é ímpar, a função:

\[x \longmapsto \sqrt[n]{x} \]

está definida para todo \(x \in \mathbb{R}\). Essa propriedade decorre do fato de que elevar um número real a uma potência ímpar sempre resulta em um valor real, independentemente de o número inicial ser positivo, negativo ou zero. Como consequência, extrair uma raiz de índice ímpar (a operação inversa) é sempre possível e nunca introduz inconsistências relacionadas a restrições de sinal. Uma equação irracional geral envolvendo uma raiz de índice ímpar pode ser escrita como:

\[\sqrt[\large{n}]{\,f(x)\,} = g(x) \quad n \in 2\mathbb{Z} + 1 \]

e pode ser transformada em uma equação algébrica equivalente simplesmente elevando ambos os lados à potência \(n\):

\[f(x) = \bigl(g(x)\bigr)^{n} \]

Nesse contexto, o radical não impõe inequações adicionais como \(f(x) \ge 0\) ou \(g(x) \ge 0\); quaisquer restrições surgem apenas das expressões fora do radical, por exemplo, quando denominadores ou outras raízes aparecem em outro ponto da equação. Um exemplo numérico simples ilustra esse comportamento:

\[\sqrt[3]{-8} = -2 \]

porque:

\[(-2)^3 = -8 \]

De modo mais geral, para qualquer número real \(a\) e qualquer índice ímpar \(n = 2k + 1\):

\[\sqrt[n]{\,a\,} = a^{1/n} \]

e o resultado permanece real. Essa correspondência entre radicais de índice ímpar e potências fracionárias explica por que equações irracionais desse tipo podem frequentemente ser tratadas por manipulação algébrica direta, sem as verificações preliminares de domínio exigidas no caso de índice par.

## Razão para manter as raízes em lados opostos

Ao resolver equações envolvendo raízes, é importante manter as raízes em lados separados do sinal de igualdade. Essa prática ajuda a evitar a introdução de soluções estranhas que podem surgir durante a potenciação. Por exemplo, considere a seguinte equação irracional:

\[\sqrt{2x} -\sqrt{x +1} = 0\]


Elevar uma raiz ao quadrado pode introduzir raízes adicionais, o que pode complicar o cálculo:

\[\begin{align} & (\sqrt{2x} -\sqrt{x +1} )^2 = 0 \\\\[2ex] & 2x -(x +1) + 2\sqrt{2x}\cdot\sqrt{x+1} = 0\\\\[2ex] \end{align} \]


Para simplificar os cálculos, é preferível isolar as raízes em lados opostos da equação sempre que possível:

\[\begin{align} & \sqrt{2x} = \sqrt{x +1} \\\\[2ex] & (\sqrt{2x})^2 = (\sqrt{x +1})^2 \\\\[2ex] & 2x = x +1 \\\\[2ex] & 2x-x = 1 \\\\[2ex] & x = 1 \end{align} \]

## Exemplo 1

Resolva a equação irracional:

\[\sqrt{x^2-2} = \sqrt{4x} \]


A equação tem a forma:

\[\sqrt[\large{n}]{f(x)} = g(x)\]

em que \(n\), o índice da raiz, é par. O conjunto admissível de soluções é determinado resolvendo o [sistema de inequações](<../systems-of-inequalities/>):

\[\begin{cases} f(x) \geq 0 \\\\[2ex] g(x) \geq 0 \\\ \end{cases}\]


Substitua \(f(x)\) e \(g(x)\) pelos polinômios sob as raízes para obter: \[\begin{cases} x^2-2 \geq 0 \\\\[2ex] 4x \geq 0 \\\ \end{cases} \]


Resolva a equação do [segundo grau](<../quadratic-equations/>) associada à primeira inequação \(x^2-2 \geq 0\) e encontre suas soluções. Neste caso, temos: \[x_{1,2} = \pm \sqrt{2} \] portanto, o domínio de existência da [inequação](<../inequalities>) é dado pelos intervalos: \[(-\infty, -\sqrt{2}] \ \cup \ [\sqrt{2}, +\infty)\]

Para a segunda inequação temos \(x \geq 0\). A interseção dos intervalos encontrados fornece o conjunto admissível de soluções. Podemos usar o método gráfico para determiná-lo visualmente:

| \[-\sqrt{2}\]| \[0\]| \[+\sqrt{2}\]|   
---|---|---|---|---  
| | | |   
| | | |   
| | | |   
| | | |   
  
O sistema admite soluções no intervalo \([\sqrt{2}, +\infty)\).


Para resolver a equação original, isole os radicais em cada lado da equação e, em seguida, eleve ambos os lados ao quadrado da seguinte forma:

\[\begin{align} & \sqrt{x^2 -2} = \sqrt{4x} \\\\[0.5em] & x^2 -2 = 4x\\\\[0.5em] & x^2 -4x -2 = 0 \end{align} \]

Isso nos dá uma [equação do segundo grau](<../quadratic-equations/>) que podemos resolver usando a [fórmula de Bhaskara](<../quadratic-formula/>).

\[\begin{align} x_{1,2} &= \frac{-(-4) \pm \sqrt{(-4)^2 -4 \cdot 1 \cdot (-2)}}{2 \cdot 1} \\\\[1ex] & = \frac{4 \pm \sqrt{16 +8}}{2} \\\\[1ex] & = \frac{4 \pm \sqrt{24}}{2} \\\\[1ex] & = \frac{4 \pm 2\sqrt{6}}{2} \\\\[1ex] & = 2 \pm \sqrt{6} \\\\[1ex] \end{align} \]


Antes de verificar as soluções, é necessário determinar se elas pertencem ao conjunto admissível \([\sqrt{2}, +\infty)\):

  * \(x_2 = 2 + \sqrt{6} \approx 4,449 \in [\sqrt{2}, +\infty)\)
  * \(x_1 = 2 - \sqrt{6} \approx -0,449 \notin [\sqrt{2}, +\infty)\)


\(x_1 = 2 - \sqrt{6}\) é uma solução estranha introduzida durante a etapa de elevar ao quadrado e deve ser descartada. Agora é necessário verificar que \(x_2 = 2 +\sqrt{6}\) satisfaz a equação original:

\[\begin{align} & \sqrt{(2 +\sqrt{6})^2 -2} = \sqrt{4\cdot(2+\sqrt{6})} \\\\[0.5em] & \sqrt{4 +4\sqrt{6} +6 -2}= \sqrt{8 +4\sqrt{6}} \\\\[0.5em] & \sqrt{8 +4\sqrt{6}} = \sqrt{8 +4\sqrt{6}}\\\\[0.5em] \end{align} \]

A igualdade é válida. Assim, a solução da equação é:

\[x = 2 + \sqrt{6}\]

## Exercícios

  * \[\text{1. } \quad \sqrt{x^2 -2x +1} = \sqrt{3}\] [solução](<../tests/irrational-equation-a-1/>)

  * \[\text{2. } \quad \sqrt{2x -x^2} = x -2 \] [solução](<../tests/irrational-equation-a-2/>)

  * \[\text{3. } \quad \sqrt{4 -x} = 3- \sqrt{5 +x} \][solução](<../tests/irrational-equation-a-3/>)

  * \[\text{4. } \quad \sqrt{3x^2 -8x} = -5 \][solução](<../tests/irrational-equation-a-4/>)

  * \[\text{5. } \quad \sqrt[3]{2x^2 +x -3} = \sqrt[3]{3} \] [solução](<../tests/irrational-equation-a-5/>)

  * \[\text{6. } \quad \sqrt{x+3} = 1 + \sqrt{2-x} \][solução](<../tests/irrational-equation-a-6/>)

  * \[\text{7. } \quad \sqrt[5]{4x-6} = 2\] [solução](<../tests/irrational-equation-a-7/>)

  * \[\text{8. } \quad \sqrt{x+100} -x = -10\] [solução](<../tests/irrational-equation-a-8/>)

  * \[\text{9. } \quad \frac{\sqrt{2x - 1}}{x - 2} = 1\] [solução](<../tests/irrational-equation-a-9/>)

  * \[\text{10. } \quad \sqrt{3 \sqrt{x-1}} = 3\] [solução](<../tests/irrational-equation-a-10/>)


##### As equações propostas foram cuidadosamente elaboradas para ajudá-lo a consolidar sua compreensão das equações irracionais. Tente resolvê-las de forma independente antes de conferir as soluções fornecidas.

## Referências selecionadas

  * **OpenStax**. [Equações com radicais](https://assets.openstax.org/oscms-prodcms/media/documents/Algebra-and-Trigonometry-2e-WEB.pdf)

  * **City University of New York**. [Álgebra e Trigonometria para a Faculdade](https://openlab.citytech.cuny.edu/shavermat1275cofall2019/files/2019/08/1566849743-AlgebraTrigBook.pdf)

  * **University of British Columbia**. [Seção de Diferenciação e Equações com Radicais](https://www.math.ubc.ca/~feldman/m101/clp/clp_notes_100.pdf)
