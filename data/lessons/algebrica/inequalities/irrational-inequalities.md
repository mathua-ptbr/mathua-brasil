> Conteúdo adaptado de [Algebrica](https://algebrica.org/irrational-inequalities/), CC BY-NC 4.0

Conceito

A estrutura do verbete é mostrada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Fácil

4

Requer

0

Habilita

Os conceitos a seguir, [Determinação do Domínio de uma Função](https://algebrica.org/determining-the-domain-of-a-function/), [Inequações do 2º Grau](https://algebrica.org/quadratic-inequalities/), [Radicais](https://algebrica.org/radicals/), [Análise de Sinais em Inequações](https://algebrica.org/sign-analysis-in-inequalities/), são exigidos como pré-requisitos para este verbete.

## Definição

Uma inequação irracional é uma inequação na qual a incógnita aparece sob um sinal de [radical](<../radicals/>) ou está elevada a um [expoente](<../powers/>) fracionário. Mais precisamente, é uma inequação da forma \(F(x) \geq 0\) ou \(F(x) > 0\) na qual pelo menos um termo contém uma expressão do tipo \(\sqrt[n]{f(x)}\) ou, equivalentemente, \(f(x)^{p/q}\) com \(q > 1\). Assim como nas [equações irracionais](/irrational-equations/), a presença de radicais impõe restrições ao [domínio](<../determining-the-domain-of-a-function/>), e essas restrições interagem de modo não trivial com o sentido da inequação.

A dificuldade central que distingue as inequações irracionais de suas correspondentes equacionais é que elevar ambos os lados a uma potência é uma operação monótona apenas sob condições específicas de sinal:

  * Quando ambos os lados são não negativos, a inequação é preservada sob potenciação de expoente par.
  * Quando o sinal de um dos lados é indeterminado, o sentido da inequação pode ser invertido ou a operação pode não ser justificada de modo algum.


###### Na prática, resolver inequações irracionais exige um controle cuidadoso dos valores admissíveis, pois as transformações algébricas podem introduzir soluções estranhas que devem ser verificadas na inequação original.

## Radicais de índice par versus radicais de índice ímpar

O comportamento de uma inequação irracional depende fundamentalmente de o índice \(n\) do radical ser par ou ímpar, e essa distinção molda toda a estratégia de resolução. Quando o índice é ímpar, a função \(\sqrt[n]{x}\) está definida e é estritamente crescente em toda a reta real, desde que se adote a convenção de valores reais que usa a [função sinal](<../sign-function/>):

\[\sqrt[n]{x} = \text{sign}(x) \cdot |x|^{1/n}\]

que estende a raiz de índice ímpar a argumentos negativos. Sob essa convenção, \(\sqrt[3]{-8} = -2\) e, mais geralmente, o radical de índice ímpar é a inversa da função potência de expoente ímpar \(t \mapsto t^n\). Como consequência, temos:

\[\sqrt[n]{f(x)} \leq \sqrt[n]{g(x)} \;\Longleftrightarrow\; f(x) \leq g(x) \]

sem quaisquer condições adicionais de domínio, pois a função é monótona em todo o \(\mathbb{R}\). O caso de índice ímpar é, portanto, o mais simples, e espelha o tratamento das equações irracionais de índice ímpar.


Quando o índice é par, a situação é mais delicada. A função \(\sqrt[n]{x}\) está definida apenas para argumentos não negativos, e sua imagem é restrita a valores não negativos. Isso significa que qualquer inequação da forma \(\sqrt[n]{f(x)} \leq g(x)\) com \(n\) par carrega restrições implícitas.

![](/diagrams/algebrica/irr-ineq-1.png)

O radicando deve ser não negativo e, dependendo do sinal de \(g(x)\), a inequação pode ser satisfeita trivialmente ou pode precisar ser elevada ao quadrado. O caso de índice par, portanto, divide-se naturalmente em subcasos conforme o sinal do lado direito.

## Formas gerais e estratégias de resolução

As inequações irracionais envolvendo raiz quadrada mais frequentemente encontradas estão descritas a seguir. Cada tipo exige um método específico de resolução. Para a inequação da forma:

\[\sqrt{f(x)} \leq g(x)\]

a resolução prossegue da seguinte maneira. Se \(g(x) < 0\), a inequação não tem solução naquele ponto, pois uma raiz quadrada é sempre não negativa. Se \(g(x) \geq 0\), a inequação é equivalente a elevar ambos os lados ao quadrado, o que é admissível porque ambos os lados são não negativos. A condição completa é, portanto, o seguinte sistema.

\[\begin{cases} f(x) \geq 0 \\\\[6pt] g(x) \geq 0 \\\\[6pt] f(x) \leq \bigl(g(x)\bigr)^2 \end{cases} \]


Para o caso a seguir, deve-se distinguir dois subcasos:

\[\sqrt{f(x)} \geq g(x)\]

  * Quando \(g(x) < 0\), a inequação é automaticamente satisfeita para todo \(x\) no domínio de \(\sqrt{f(x)}\), pois o lado esquerdo é não negativo e, portanto, sempre maior que uma quantidade negativa.

  * Quando \(g(x) \geq 0\), ambos os lados são não negativos e pode-se elevar ao quadrado, obtendo o seguinte sistema.


\[\begin{cases} f(x) \geq 0 \\\\[6pt] g(x) \geq 0 \\\\[6pt] f(x) \geq \bigl(g(x)\bigr)^2 \end{cases} \]

A solução completa é, então, a união dos dois subcasos.


Para a inequação da forma:

\[\sqrt{f(x)} \leq \sqrt{g(x)}\]

como ambos os lados são não negativos onde quer que estejam definidos, elevar ao quadrado é sempre admissível quando ambos os radicandos são não negativos, e o sistema reduz-se ao seguinte.

\[\begin{cases} f(x) \geq 0 \\\\[6pt] g(x) \geq 0 \\\\[6pt] f(x) \leq g(x) \end{cases} \]

Resolver uma inequação irracional segue o mesmo princípio fundamental de resolver uma equação irracional: elimina-se o radical elevando ambos os lados à potência apropriada e, em seguida, analisa-se a inequação algébrica resultante juntamente com as condições de domínio impostas pelo radical. A diferença fundamental é que o sentido da inequação deve ser monitorado cuidadosamente a cada passo, pois elevar ao quadrado é uma operação monótona apenas nos reais não negativos.

## Passos típicos de resolução

Independentemente da forma específica da inequação, o processo de resolução segue uma sequência consistente de passos.

  * Determinar o domínio imposto pelos radicais.
  * Analisar o sinal do lado não radical.
  * Elevar ao quadrado apenas quando ambos os lados são não negativos.
  * Resolver a inequação algébrica resultante.
  * Fazer a interseção com as condições de domínio.


###### Cada passo depende do anterior: pular a análise de domínio ou ignorar o sinal do lado direito são as duas fontes de erro mais comuns na resolução de inequações irracionais.

## Exemplo 1

Considere a seguinte inequação:

\[\sqrt{2x - 1} \leq x - 2 \]

O lado esquerdo está definido apenas quando o radicando é não negativo, então a primeira condição a impor é \(2x - 1 \geq 0\), isto é, \(x \geq \frac{1}{2}\). Como a raiz quadrada é sempre não negativa, o lado direito também deve ser não negativo para que a inequação seja satisfatível: exige-se \(x - 2 \geq 0\), isto é, \(x \geq 2\).

Sob essas duas condições, ambos os lados são não negativos, e elevar ambos os lados ao quadrado é uma operação válida que preserva o sentido da inequação. O problema reduz-se ao seguinte sistema.

\[\begin{cases} x \geq \dfrac{1}{2} \\\\[6pt] x \geq 2 \\\\[6pt] 2x - 1 \leq (x-2)^2 \end{cases} \]

Expandindo o lado direito da terceira inequação, obtém-se \((x-2)^2 = x^2 - 4x + 4\), então a inequação torna-se \(2x - 1 \leq x^2 - 4x + 4\), isto é, \(x^2 - 6x + 5 \geq 0\). As [raízes](<../roots-of-a-polynomial/>) da [equação do 2º grau](<../quadratic-equations/>) associada \(x^2 - 6x + 5 = 0\) são \(x = 1\) e \(x = 5\), então a expressão quadrática é não negativa fora do intervalo \([1, 5]\), dando \(x \leq 1\) ou \(x \geq 5\).

Fazendo a interseção das três condições: as duas primeiras exigem \(x \geq 2\), e a terceira exige \(x \leq 1\) ou \(x \geq 5\). Dentro da região \(x \geq 2\), apenas a parte \(x \geq 5\) sobrevive. Representar as condições na reta real dá a seguinte figura.

| \[\dfrac{1}{2}\]| \[1\]| \[2\]| \[5\]|   
---|---|---|---|---|---  
| | | | |   
| | | | |   
| | | | |   
| | | | |   
| | | | |   
  
A linha destacada representa a interseção das condições: a solução é o conjunto de valores de \(x\) para os quais ambas as inequações são satisfeitas simultaneamente.

A solução é, portanto, o intervalo \([5, +\infty)\).

## Exemplo 2

Considere a seguinte inequação:

\[\sqrt{x^2 - 3x} \geq x - 1 \]

O [domínio](<../determining-the-domain-of-a-function/>) exige \(x^2 - 3x \geq 0\), isto é, \(x(x-3) \geq 0\), o que vale para \(x \leq 0\) ou \(x \geq 3\). Distinguem-se agora dois subcasos conforme o sinal do lado direito.

O primeiro caso é \(x - 1 < 0\), isto é, \(x < 1\). Nessa região, o lado direito é negativo e o lado esquerdo é não negativo, então a inequação é automaticamente satisfeita. A contribuição desse subcaso é a interseção de \(x < 1\) com o domínio \(x \leq 0\) ou \(x \geq 3\), o que dá \(x \leq 0\).

O segundo caso é \(x - 1 \geq 0\), isto é, \(x \geq 1\). Ambos os lados são não negativos e elevar ao quadrado é admissível. A inequação torna-se \(x^2 - 3x \geq (x-1)^2 = x^2 - 2x + 1\), isto é, \(-3x \geq -2x + 1\), logo \(-x \geq 1\), dando \(x \leq -1\). Isso deve ser intersectado com \(x \geq 1\) e com o domínio: a interseção é vazia.

Reunindo os dois subcasos, a solução completa é \((-\infty, 0]\). Representar as condições na reta real dá a seguinte figura.

| \[0\]| \[1\]| \[3\]|   
---|---|---|---|---  
| | | |   
| | | |   
| | | |   
| | | |   
| | | |   
  
A linha destacada representa a interseção das condições: a solução é o conjunto de valores de \(x\) para os quais ambas as inequações são satisfeitas simultaneamente.

A solução é, portanto, o intervalo \((-\infty, 0]\).

## Exemplo 3

Considere a seguinte inequação:

\[\sqrt{x^2 - x - 6} \leq \sqrt{2x + 2} \]

Como ambos os lados envolvem raízes quadradas, ambos os radicandos devem ser não negativos. As condições de domínio são \(x^2 - x - 6 \geq 0\) e \(2x + 2 \geq 0\). A primeira fatora-se como \((x-3)(x+2) \geq 0\), dando \(x \leq -2\) ou \(x \geq 3\). A segunda dá \(x \geq -1\). A interseção dessas duas condições é \(x \geq 3\).

Como ambos os lados são não negativos no domínio, elevar ao quadrado é admissível e a inequação é equivalente a \(x^2 - x - 6 \leq 2x + 2\), isto é, \(x^2 - 3x - 8 \leq 0\). As raízes de \(x^2 - 3x - 8 = 0\) são as seguintes.

\[x = \frac{3 \pm \sqrt{9 + 32}}{2} = \frac{3 \pm \sqrt{41}}{2} \]

Como \(\sqrt{41} \approx 6,40\), as raízes são aproximadamente \(x \approx -1,70\) e \(x \approx 4,70\). A expressão quadrática é não positiva entre as raízes, então a inequação vale para:

\[\frac{3 - \sqrt{41}}{2} \leq x \leq \frac{3 + \sqrt{41}}{2}\]

Representar as condições na reta real dá a seguinte figura.

| \[-2\]| \[\frac{3-\sqrt{41}}{2}\]| \[-1\]| \[3\]| \[\frac{3+\sqrt{41}}{2}\]|   
---|---|---|---|---|---|---  
| | | | | |   
| | | | | |   
| | | | | |   
| | | | | |   
| | | | | |   
| | | | | |   
  
A linha destacada representa a interseção das condições: a solução é o conjunto de valores de \(x\) para os quais ambas as inequações são satisfeitas simultaneamente.

A solução é, portanto, o intervalo fechado:

\[\left[3,\, \dfrac{3 + \sqrt{41}}{2}\right]\]

## Exemplo 4

Consideramos agora uma situação mais geral na qual o lado direito contém um [parâmetro real](<../equations-with-parameters/>) \(k\). A estrutura do conjunto solução depende do valor de \(k\), e uma discussão completa exige uma análise de casos. Considere a seguinte inequação.

\[\sqrt{x + 4} \leq k \]

O domínio exige \(x + 4 \geq 0\), isto é, \(x \geq -4\). O comportamento da solução depende, então, do sinal de \(k\).

Se \(k < 0\), o lado direito é negativo enquanto o lado esquerdo é sempre não negativo, então a inequação nunca é satisfeita. Não há solução.

Se \(k = 0\), a inequação reduz-se a \(\sqrt{x + 4} \leq 0\). Como a raiz quadrada é sempre não negativa, a única possibilidade é \(\sqrt{x + 4} = 0\), isto é, \(x = -4\). A solução é o único ponto \({-4}\).

Se \(k > 0\), ambos os lados são não negativos e elevar ao quadrado é admissível. A inequação torna-se \(x + 4 \leq k^2\), isto é, \(x \leq k^2 - 4\). Fazendo a interseção com o domínio \(x \geq -4\), a solução é o seguinte intervalo fechado.

\[-4 \leq x \leq k^2 - 4 \]

Esse intervalo é não vazio sempre que \(k^2 - 4 \geq -4\), isto é, sempre que \(k^2 \geq 0\), o que é sempre verdadeiro. Representar a solução na reta real para o caso \(k > 0\) dá a seguinte figura.

| \[-4\]| \[k^2-4\]|   
---|---|---|---  
| | |   
| | |   
| | |   
  
Observe que, quando \(k \to 0^+\), a extremidade direita \(k^2 - 4\) aproxima-se de \(-4\) pela direita, e o intervalo encolhe até o único ponto \({-4}\), de modo consistente com o caso \(k = 0\).

A solução é, portanto, o intervalo fechado:

\[[-4,\, k^2 - 4]\]

## Radicais aninhados

Um nível adicional de complexidade surge quando os radicais estão aninhados, como em inequações da forma:

\[\sqrt{a + \sqrt{f(x)}} \leq g(x)\]

Nesses casos, o procedimento descrito acima deve ser aplicado iterativamente: primeiro isola-se o radical externo e eleva-se ao quadrado, depois trata-se o radical interno repetindo a mesma análise. A cada passo, as condições de domínio acumulam-se, e a interseção de todas elas deve ser levada até a solução final. As mesmas considerações de monotonicidade aplicam-se em cada nível de aninhamento.
