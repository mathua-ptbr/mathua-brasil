> Conteúdo adaptado de [Algebrica](https://algebrica.org/determining-the-domain-of-a-function/), CC BY-NC 4.0

## Um método sistemático para determinar o domínio de uma função

Na introdução às [funções](<../functions>), discutimos a ideia de domínio de uma função, isto é, o conjunto de valores de entrada para os quais uma expressão tem significado matemático. Também examinamos como determinar o domínio de famílias básicas de funções, como [polinômios](<../polynomials/>), [radicais](<../radicals/>), [logaritmos](<../logarithms/>) e expressões [trigonométricas](<../sine-and-cosine/>).

Na prática, porém, frequentemente encontramos expressões mais elaboradas que combinam vários tipos de funções em uma única fórmula. Nessas situações, identificar o domínio nem sempre é imediato, porque cada componente interna pode introduzir suas próprias restrições. Ao lidar com esses casos, a estratégia mais eficaz pode ser resumida nos seguintes passos:

  * Comece examinando os componentes internos da expressão e determine o domínio exigido por cada um deles.
  * Avance para fora, camada por camada, propagando as restrições impostas por cada nova operação ou função envolvida.
  * Combine todas as condições resultantes tomando sua interseção, pois o domínio global consiste apenas nos valores que satisfazem todas as restrições simultaneamente.


Para entender como esse procedimento funciona na prática, é útil passar diretamente a um exemplo concreto e aplicar cada passo a expressões reais.

## Tipos de intervalos

Ao estudar o domínio de uma função, é útil recordar como os intervalos reais são definidos, pois o domínio é sempre expresso como uma união de tais conjuntos. Os intervalos descrevem porções contínuas da reta real e fornecem uma maneira compacta de especificar quais valores de \(x\) são permitidos. Um primeiro tipo é o intervalo aberto, que contém todos os pontos estritamente entre dois extremos, excluindo os próprios extremos. Na forma descritiva, escreve-se  
\[\lbrace\,x : a < x < b\,\rbrace \] e na notação de intervalo aparece como: \[(a,\,b) \] Essa notação é particularmente conveniente quando os valores \(a\) e \(b\) correspondem a pontos onde a função não está definida ou onde ocorre uma descontinuidade. Graficamente, as ilustrações no Algebrica seguirão essa convenção. Os extremos \(a\) e \(b\) são mostrados como círculos abertos para indicar que não estão incluídos no intervalo, enquanto o segmento que os conecta representa todos os valores estritamente entre \(a\) e \(b\). Essa notação visual torna um intervalo aberto imediatamente reconhecível, enfatizando claramente que seus extremos são excluídos.

| \[a\]| \[b\]|   
---|---|---|---  
| | |   
| | |   
  
O segundo tipo é o intervalo fechado, que inclui ambos os extremos. Na forma descritiva, escreve-se: \[\lbrace\,x : a \le x \le b\,\rbrace \] e a notação de intervalo correspondente é  
\[[\,a,\,b\,] \] Essa representação é típica quando a função está definida e é contínua mesmo nos pontos de fronteira \(a\) e \(b\). No mesmo espírito da ilustração mostrada acima, o intervalo fechado é representado graficamente preenchendo os extremos \(a\) e \(b\). Os pontos sólidos indicam que ambos os valores de fronteira estão incluídos, enquanto o segmento entre eles representa todos os pontos de \(a\) a \(b\). Essa convenção torna a estrutura de um intervalo fechado imediatamente clara, enfatizando que seus extremos fazem parte do conjunto.

| \[a\]| \[b\]|   
---|---|---|---  
| | |   
| | |   
  
Naturalmente, é fácil ver que outras combinações de extremos abertos e fechados também são possíveis. Por exemplo, pode-se ter um intervalo semifechado como \([a, +\infty)\), ou, mais geralmente, intervalos que misturam inclusão e exclusão em suas fronteiras, como \((a, b]\). Essas formas são ilustradas na figura abaixo e são comumente usadas ao descrever domínios que se estendem indefinidamente ou que começam a partir de um valor de fronteira específico.

| \[a\]| \[b\]|   
---|---|---|---  
| | |   
| | |   
| | |   
  
A notação gráfica introduzida acima é particularmente útil porque permite identificar o domínio de uma função rapidamente. Quando várias condições de existência surgem de diferentes componentes da expressão, cada condição pode ser representada como seu próprio diagrama de intervalo. O domínio global é então obtido **intersectando essas condições**: em outras palavras, apenas os intervalos que aparecem simultaneamente em todas as linhas do diagrama formam o conjunto de valores admissíveis para \(x\). Essa abordagem visual torna a estrutura do domínio clara e ajuda a evitar erros ao combinar múltiplas restrições.

## Domínio de funções elementares

Como ponto adicional a ter em mente, é útil resumir as restrições de domínio induzidas pelas expressões mais comuns:

  * **Polinômios:** sempre definidos em \(\mathbb{R}.\)
  * **Funções racionais:** denominador \(\neq 0.\)
  * **Raízes de índice par:** radicando \(\gt 0.\)
  * **Raízes de índice ímpar:** sempre definidas em \(\mathbb{R}.\)
  * **Logaritmos:** argumento \(> 0\), base \(> 0\), base \(\neq 1.\)
  * **Valores absolutos:** sempre definidos em \(\mathbb{R}.\)
  * **Funções trigonométricas:** sempre definidas em \(\mathbb{R}.\)
  * **Funções trigonométricas inversas:** argumento dentro de limites específicos


## Exemplo 1

Para dar um exemplo de como o método gráfico é usado, consideremos a função:

\[f(x) = \log(x - 1) + \sqrt{x + 4} \]

Para determinar seu domínio, cada componente deve ser examinado separadamente, pois a função está definida apenas para os valores de \(x\) que satisfazem todas as condições subjacentes ao mesmo tempo.


O termo logarítmico \(\log(x - 1)\) exige que seu argumento seja estritamente positivo. Isso leva à condição: \[x - 1 > 0 \]

o que significa que apenas valores maiores que 1 são admissíveis. Qualquer valor menor ou igual a 1 viola imediatamente a definição do logaritmo. Graficamente, podemos representar a condição da seguinte forma:

| \[1\]|   
---|---|---  
| |   
| |   
  
O termo com raiz quadrada \(\sqrt{x + 4}\) exige que seu argumento seja não negativo. Essa condição é expressa por: \[x + 4 \ge 0 \] portanto os valores \(x \ge -4\) são permitidos. Comparada à restrição logarítmica, essa exigência é menos restritiva, pois todo valor maior que 1 é automaticamente maior que \(-4\). Adicionando esse resultado ao diagrama anterior, obtemos:

| \[-4\]| \[1\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
Reunindo tudo, o domínio da função é obtido intersectando as duas condições \(x > 1\) e \(x \ge -4\). Como \(x > 1\) já implica \(x \ge -4\), a interseção se reduz à simples inequação \(x > 1)\).

Portanto, o domínio da função é representado pelo segmento preto destacado, que corresponde ao intervalo: \[(1, +\infty) \]

## Exemplo 2

Consideremos um exemplo relativamente simples que já combina uma raiz quadrada, um logaritmo e uma função trigonométrica. A função é dada por:

\[f(x) = \sqrt{\frac{\log(2 + \sin x)}{\sinh(x)}} \]

À primeira vista, determinar o domínio dessa função não é totalmente direto. Uma observação inicial que podemos fazer, no entanto, é que a presença de um termo trigonométrico sugere que quaisquer condições obtidas provavelmente se repetirão periodicamente. Aplicamos agora o método descrito acima, examinando passo a passo as restrições de domínio introduzidas por cada componente individual da expressão, começando pelos elementos mais internos.


O primeiro elemento que encontramos é o [logaritmo](<../logarithms>): \[\log(2 + \sin x)\]

Como o logaritmo está definido apenas para valores estritamente positivos, exigimos:

\[2 + \sin x > 0\]

Como \(\sin x\) varia entre \(-1\) e 1, o menor valor que essa expressão pode assumir é \(2 - 1 = 1\), que já é positivo. Isso significa que o logaritmo não introduz restrição ao domínio, pois seu argumento é positivo para todo valor real de \(x\).


Avançando um passo para fora, o próprio logaritmo aparece no numerador de uma fração cujo denominador é \(\sinh(x)\). Um denominador não pode ser zero, pois a divisão por zero não está definida nos [números reais](<../types-of-numbers>), então devemos excluir os valores de \(x\) para os quais \(\sinh(x) = 0\). O seno hiperbólico se anula apenas em \(x = 0\), portanto esse ponto deve ser removido do domínio.


Por fim, a fração inteira aparece sob uma raiz quadrada, o que exige que seu argumento seja não negativo.

  * O numerador \(\log(2 + \sin x)\) é sempre não negativo e se anula precisamente quando \(\sin x = -1\), isto é, nos pontos \(x = -\frac{\pi}{2} + 2k\pi\). Nesses pontos, a fração é igual a zero e, portanto, aceitável, desde que o denominador seja diferente de zero, o que sempre ocorre exceto em \(x = 0\), já excluído.

  * Para todos os outros valores, \(\log(2 + \sin x)\) é estritamente positivo, então o sinal da fração inteira depende apenas do sinal de \(\sinh(x)\). O seno hiperbólico é positivo para \(x > 0\) e negativo para \(x < 0\). Como o radicando deve ser não negativo, a fração é admissível exatamente quando \(x > 0\), ou quando o numerador é zero.


Reunindo essas observações, o domínio consiste em todos os \(x\) maiores que zero, juntamente com os pontos isolados onde \(\sin x = -1\). Portanto, o domínio é:

\[(0, +\infty) \;\cup\; \left\\{ -\frac{\pi}{2} + 2k\pi \,\middle|\, k \in \mathbb{Z} \right\\} \]

## Exemplo 3

Consideremos outro exemplo e determinemos o domínio da função:

\[f(x) = \sqrt{\cos^{2}(3x - 1) - \log\\!\bigl(5 - |2x|\bigr)} \]

Determinamos o domínio examinando a expressão de dentro para fora, identificando as restrições introduzidas por cada componente e combinando-as ao final. O primeiro elemento que impõe uma restrição é o logaritmo. Como o logaritmo natural aceita apenas argumentos estritamente positivos, devemos exigir

\[5 - |2x| > 0 \]

Resolvendo essa [inequação](<../linear-inequalities/>), que envolve um [valor absoluto](<../absolute-value/>), obtemos:

\[|2x| < 5 \quad \rightarrow \quad -\frac{5}{2} < x < \frac{5}{2} \]


A parte trigonométrica, \(\cos^{2}(3x - 1)\), não introduz restrições adicionais, pois a [função cosseno](<../cosine-function/>) e seu quadrado estão definidos para todos os valores reais de \(x\).


Avançamos agora um nível para fora e consideramos a expressão inteira dentro da raiz quadrada. Uma raiz quadrada está definida apenas quando seu argumento é não negativo, então devemos impor

\[\cos^{2}(3x - 1) - \log(5 - |2x|) \ge 0 \]

Essa inequação relaciona dois termos com comportamentos muito diferentes. O cosseno ao quadrado oscila entre 0 e 1, enquanto o logaritmo varia no intervalo \((-5/2,\; 5/2)\) e se torna arbitrariamente grande à medida que \(|2x|\) se aproxima de 5 por baixo. A inequação, portanto, vale apenas para os valores de \(x\) para os quais o termo logarítmico não excede o valor do cosseno ao quadrado. Em outras palavras, devemos ter:

\[\log(5 - |2x|) \le \cos^{2}(3x - 1) \]

O conjunto de soluções dessa inequação está contido no intervalo \((-5/2, 5/2)\), pois fora desse intervalo o logaritmo não estaria mais definido. Por fim, combinamos todas as restrições intersectando-as, pois a função está definida apenas quando todas as condições são satisfeitas simultaneamente. O logaritmo fornece o intervalo

\[-\frac{5}{2} < x < \frac{5}{2} \]

e dentro desse intervalo devemos adicionalmente selecionar apenas os valores de \(x\) para os quais

\[\cos^{2}(3x - 1) - \log(5 - |2x|) \ge 0 \]

Em conclusão, o domínio da função é dado por todos os valores reais \(x\) tais que:  
\[x \in \left(-\frac{5}{2},\, \frac{5}{2}\right) \]
