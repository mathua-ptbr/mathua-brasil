> Conteúdo proveniente de [OpenStax Prealgebra](https://openstax.org/books/prealgebra/pages/1-introduction) de Marecek & Anthony-Smith, CC BY-NC-SA 4.0

## 2.5 Fatoração em primos e o mínimo múltiplo comum

### Objetivos de aprendizagem

Ao final desta seção, você será capaz de:

- Encontrar a fatoração em primos de um número composto
- Encontrar o mínimo múltiplo comum (MMC) de dois números

### Encontrar a fatoração em primos de um número composto

Na seção anterior, encontramos os fatores de um número. Os números primos têm apenas dois fatores: o número 1 e o próprio número primo. Os números compostos têm mais de dois fatores, e todo número composto pode ser escrito como um produto único de primos. Isso é chamado de fatoração em primos de um número. Quando escrevemos a fatoração em primos de um número, estamos reescrevendo o número como um produto de primos. Encontrar a fatoração em primos de um número composto vai ajudar você mais adiante neste curso.

### Fatoração em primos

A fatoração em primos de um número é o produto de números primos que resulta nesse número.

### Matemática com material manipulável

Fazer a atividade de Matemática com material manipulável “Números primos” vai ajudar você a desenvolver uma melhor noção dos números primos.

Você pode querer consultar a lista a seguir de números primos menores que 50 enquanto trabalha nesta seção.

$$
2,3,5,7,11,13,17,19,23,29,31,37,41,43,47
$$

#### Fatoração em primos usando o método da árvore de fatores

Uma maneira de encontrar a fatoração em primos de um número é fazer uma árvore de fatores. Começamos escrevendo o número e, em seguida, escrevendo-o como o produto de dois fatores. Escrevemos os fatores abaixo do número e os ligamos ao número com um pequeno segmento de reta, um “ramo” da árvore de fatores.

Se um fator é primo, nós o circulamos (como um broto em uma árvore) e não fatoramos mais esse “ramo”. Se um fator não é primo, repetimos esse processo, escrevendo-o como o produto de dois fatores e acrescentando novos ramos à árvore.

Continuamos até que todos os ramos terminem em um primo. Quando a árvore de fatores está completa, os primos circulados nos dão a fatoração em primos.

Por exemplo, vamos encontrar a fatoração em primos de 36. Podemos começar com qualquer par de fatores, como 3 e 12. Escrevemos 3 e 12 abaixo de 36 com ramos ligando-os.

O fator 3 é primo, então o circulamos. O fator 12 é composto, então precisamos encontrar seus fatores. Vamos usar 3 e 4. Escrevemos esses fatores na árvore sob o 12.

O fator 3 é primo, então o circulamos. O fator 4 é composto e se fatora em $2 \cdot 2.$ Escrevemos esses fatores sob o 4. Como 2 é primo, circulamos os dois $2\text{s}.$

A fatoração em primos é o produto dos primos circulados. Em geral, escrevemos a fatoração em primos em ordem do menor para o maior.

$$
2 \cdot 2 \cdot 3 \cdot 3
$$

Em casos como este, em que alguns dos fatores primos se repetem, podemos escrever a fatoração em primos na forma exponencial.

$$
\begin{matrix}
{2 \cdot 2 \cdot 3 \cdot 3} \\
 \\
{2^{2} \cdot 3^{2}}
\end{matrix}
$$

Observe que poderíamos ter começado nossa árvore de fatores com qualquer par de fatores de 36. Escolhemos 12 e 3, mas o resultado teria sido o mesmo se tivéssemos começado com 2 e 18, 4 e $9,\text{ou}\ 6\ \text{e}\ 6.$

### Como fazer

#### Encontrar a fatoração em primos de um número composto usando o método da árvore.

1.  Passo 1. Encontre qualquer par de fatores do número dado e use esses números para criar dois ramos.
2.  Passo 2. Se um fator é primo, esse ramo está completo. Circule o primo.
3.  Passo 3. Se um fator não é primo, escreva-o como o produto de um par de fatores e continue o processo.
4.  Passo 4. Escreva o número composto como o produto de todos os primos circulados.

### Exemplo 2.48

Encontre a fatoração em primos de 48 usando o método da árvore de fatores.

#### Solução

<table class="unnumbered unstyled" data-id="eip-id1168466026521" data-label="" data-summary="The figure shows multiple factor trees with the number 48 at the top. In the first tree two branches are splitting out from under 48. The branches use the factor pair 2 and 24 with 24 at the end of the right branch and 2 at the end of the left branch. Two has a circle around it to show that it is prime and that branch is complete. In the next tree the previous tree is repeated, but now with two branches splitting out from under 24. The branches use the factor pair 4 and 6 with 6 at the end of the right branch and 4 at the end of the left branch. Neither of these factors is circled because they are not prime. In the last tree the previous tree is repeated, but now with two branches splitting out from under 4 and two branches splitting out from under 6. The branches under 4 use the factor pair 2 and 2. Both of these two&#39;s are circled to show that they are prime and that branch is complete. The branches under 6 use the factor pair 2 and 3. Both of these numbers are circled to show that they are prime and that branch is complete. The prime factorization of the number 48 is made up of all of the circled numbers from the factor tree which is 2, 2, 2, 2, and 3. The prime factorization can be written as 2 times 2 times 2 times 2 times 3 or using exponents for repeated multiplication of 2 it can be written as 2 to the fourth power times 3." role="presentation">
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<tbody>
<tr>
<td><p>Podemos começar nossa árvore usando qualquer par de fatores de 48. Vamos usar 2 e 24.</p>
<p>Circulamos o 2 porque ele é primo e, assim, esse ramo está completo.</p></td>
<td></td>
</tr>
<tr>
<td>Agora vamos fatorar 24. Vamos usar 4 e 6.</td>
<td></td>
</tr>
<tr>
<td><p>Nenhum dos fatores é primo, então não circulamos nenhum deles.<br />
Fatoramos o 4, usando 2 e 2.<br />
Fatoramos o 6, usando 2 e 3.</p>
<p>Circulamos os 2s e o 3, pois eles são primos. Agora todos os ramos terminam em um primo.</p></td>
<td></td>
</tr>
<tr>
<td>Escreva o produto dos números circulados.</td>
<td>$2 ⋅ 2 ⋅ 2 ⋅ 2 ⋅ 3$</td>
</tr>
<tr>
<td>Escreva na forma exponencial.</td>
<td>$2^{4} ⋅ 3$</td>
</tr>
</tbody>
</table>

Verifique isso por conta própria multiplicando todos os fatores. O resultado deve ser 48.

### Tente 2.95

Encontre a fatoração em primos usando o método da árvore de fatores: 80

### Tente 2.96

Encontre a fatoração em primos usando o método da árvore de fatores: 60

### Exemplo 2.49

Encontre a fatoração em primos de 84 usando o método da árvore de fatores.

#### Solução

<table class="unnumbered unstyled" data-id="eip-id1168467446629" data-label="" data-summary="The figure shows two factor trees with the number 84 at the top. In the first tree two branches are splitting out from under 84. The branches use the factor pair 4 and 21 with 21 at the end of the right branch and 4 at the end of the left branch. In the last tree the previous tree is repeated, but now with two branches splitting out from under 4 and two branches splitting out from under 21. The branches under 4 use the factor pair 2 and 2. Both of these two&#39;s are circled to show that they are prime and that branch is complete. The branches under 21 use the factor pair 3 and 7. Both of these numbers are circled to show that they are prime and that branch is complete. The prime factorization of the number 84 is made up of all of the circled numbers from the factor tree which is 2, 2, 3, and 7. The prime factorization can be written as 2 times 2 times 3 times 7 or using exponents for repeated multiplication of 2 it can be written as 2 squared times 3 times 7." role="presentation">
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<tbody>
<tr>
<td><p>Começamos com o par de fatores 4 e 21.</p>
<p>Nenhum dos fatores é primo, então os fatoramos mais.</p></td>
<td></td>
</tr>
<tr>
<td>Agora os fatores são todos primos, então os circulamos.</td>
<td></td>
</tr>
<tr>
<td>Em seguida, escrevemos 84 como o produto de todos os primos circulados.</td>
<td>$2 ⋅ 2 ⋅ 3 ⋅ 7$<br />
$2^{2} ⋅ 3 ⋅ 7$</td>
</tr>
</tbody>
</table>

Desenhe uma árvore de fatores de 84.

### Tente 2.97

Encontre a fatoração em primos usando o método da árvore de fatores: 126

### Tente 2.98

Encontre a fatoração em primos usando o método da árvore de fatores: 294

#### Fatoração em primos usando o método da escada

O método da escada é outra maneira de encontrar os fatores primos de um número composto. Ele leva ao mesmo resultado que o método da árvore de fatores. Algumas pessoas preferem o método da escada ao método da árvore de fatores, e vice-versa.

Para começar a construir a “escada”, divida o número dado pelo seu menor fator primo. Por exemplo, para iniciar a escada de 36, dividimos 36 por 2, o menor fator primo de 36.

Para acrescentar um “degrau” à escada, continuamos dividindo pelo mesmo primo até que ele não divida mais de forma exata.

Em seguida, dividimos pelo próximo primo; então dividimos 9 por 3.

Continuamos dividindo ao longo da escada dessa maneira até que o quociente seja primo. Como o quociente, 3, é primo, paramos aqui.

Você percebe por que o método da escada às vezes é chamado de divisão empilhada?

A fatoração em primos é o produto de todos os primos nos lados e no topo da escada.

$$
\begin{matrix}
{2 \cdot 2 \cdot 3 \cdot 3} \\
 \\
{2^{2} \cdot 3^{2}}
\end{matrix}
$$

Observe que o resultado é o mesmo que obtivemos com o método da árvore de fatores.

### Como fazer

#### Encontrar a fatoração em primos de um número composto usando o método da escada.

1.  Passo 1. Divida o número pelo menor primo.
2.  Passo 2. Continue dividindo por esse primo até que ele não divida mais de forma exata.
3.  Passo 3. Divida pelo próximo primo até que ele não divida mais de forma exata.
4.  Passo 4. Continue até que o quociente seja um primo.
5.  Passo 5. Escreva o número composto como o produto de todos os primos nos lados e no topo da escada.

### Exemplo 2.50

Encontre a fatoração em primos de 120 usando o método da escada.

#### Solução

<table class="unnumbered unstyled" data-id="eip-id1168468590158" data-label="" data-summary="The image shows multiple figures of ladder division. The first figure shows the division of 2 into 120 to get the quotient 60. Two is chosen to divide into 120 because it is the smallest prime number that is a factor of 120. This division is represented using a division bracket with 2 on the outside left of the bracket, 120 inside the bracket and 60 above the 120, outside the bracket. The next figure shows continuing to divide by 2 until it no longer divides evenly. The previous division repeated, but now with another division bracket written around the 60 with a 2 on the outside left of the bracket and a 30 above the 60, outside of the bracket. Since 30 is still divisible by 2 another division bracket is written around the 30 with a 2 on the outside left of the bracket and a 15 above the 30, outside of the bracket. The number 15 is not divisible by 2, but it is divisible by the next prime, 3. The next figure shows the previous figure with another division bracket written around the 15 with a 3 on the outside left of the bracket and a 5 above the 15, outside of the bracket. The quotient 5 is prime, so the ladder is complete.  The prime factorization of the number 120 is made up of all of the numbers from outside of the division brackets which are 2, 2, 2, 3, and 5. The prime factorization can be written as 2 times 2 times 2 times 3 times 5 or using exponents for repeated multiplication of 2 it can be written as 2 to the third power times 3 times 5." role="presentation">
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<tbody>
<tr>
<td>Divida o número pelo menor primo, que é 2.</td>
<td></td>
</tr>
<tr>
<td>Continue dividindo por 2 até que ele não divida mais de forma exata.</td>
<td></td>
</tr>
<tr>
<td>Divida pelo próximo primo, 3.</td>
<td></td>
</tr>
<tr>
<td>O quociente, 5, é primo, então a escada está completa. Escreva a fatoração em primos de 120.</td>
<td>$2 ⋅ 2 ⋅ 2 ⋅ 3 ⋅ 5$<br />
$2^{3} ⋅ 3 ⋅ 5$</td>
</tr>
</tbody>
</table>

Verifique isso por conta própria multiplicando os fatores. O resultado deve ser 120.

### Tente 2.99

Encontre a fatoração em primos usando o método da escada: 80

### Tente 2.100

Encontre a fatoração em primos usando o método da escada: 60

### Exemplo 2.51

Encontre a fatoração em primos de 48 usando o método da escada.

#### Solução

<table class="unnumbered unstyled" data-id="eip-id1168469467686" data-label="" data-summary="The image shows multiple figures of ladder division. The first figure shows the division of 2 into 48 to get the quotient 24. Two is chosen to divide into 48 because it is the smallest prime number that is a factor of 48. This division is represented using a division bracket with 2 on the outside left of the bracket, 48 inside the bracket and 24 above the 48, outside the bracket. The next figure shows continuing to divide by 2 until it no longer divides evenly. The previous division is repeated, but now with another division bracket written around the 24 with a 2 on the outside left of the bracket and a 12 above the 24, outside of the bracket. Since 12 is still divisible by 2 another division bracket is written around the 12 with a 2 on the outside left of the bracket and a 6 above the 30, outside of the bracket. The number 6 is still divisible by 2 so, another division bracket is written around the 6 with a 2 on the outside left of the bracket and a 3 above the 6, outside of the bracket. The quotient 3 is prime, so the ladder is complete.  The prime factorization of the number 48 is made up of all of the numbers from outside of the division brackets which are 2, 2, 2, 2, and 3. The prime factorization can be written as 2 times 2 times 2 times 2 times 3 or using exponents for repeated multiplication of 2 it can be written as 2 to the fourth power times 3." role="presentation">
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<tbody>
<tr>
<td>Divida o número pelo menor primo, 2.</td>
<td></td>
</tr>
<tr>
<td>Continue dividindo por 2 até que ele não divida mais de forma exata.</td>
<td></td>
</tr>
<tr>
<td>O quociente, 3, é primo, então a escada está completa. Escreva a fatoração em primos de 48.</td>
<td>$2 ⋅ 2 ⋅ 2 ⋅ 2 ⋅ 3$<br />
$2^{4} ⋅ 3$</td>
</tr>
</tbody>
</table>

### Tente 2.101

Encontre a fatoração em primos usando o método da escada. 126

### Tente 2.102

Encontre a fatoração em primos usando o método da escada. 294

### Encontrar o mínimo múltiplo comum (MMC) de dois números

Uma das razões pelas quais estudamos múltiplos e primos é usar essas técnicas para encontrar o mínimo múltiplo comum de dois números. Isso será útil quando somarmos e subtrairmos frações com denominadores diferentes.

#### Método da listagem de múltiplos

Um múltiplo comum de dois números é um número que é múltiplo de ambos os números. Suponha que queiramos encontrar múltiplos comuns de 10 e 25. Podemos listar os primeiros vários múltiplos de cada número. Em seguida, procuramos múltiplos que sejam comuns às duas listas; esses são os múltiplos comuns.

$$
\begin{array}{l}
{10\text{:}10,20,30,40,\ 50,60,70,80,90,100,110,\text{…}} \\
{25\text{:}25,\ 50,75,\ 100,125,\text{…}}
\end{array}
$$

Vemos que 50 e 100 aparecem nas duas listas. Eles são múltiplos comuns de 10 e 25. Encontraríamos mais múltiplos comuns se continuássemos a lista de múltiplos de cada um.

O menor número que é múltiplo de dois números é chamado de mínimo múltiplo comum (MMC). Assim, o menor MMC de 10 e 25 é 50.

### Como fazer

#### Encontrar o mínimo múltiplo comum (MMC) de dois números listando múltiplos.

1.  Passo 1. Liste os primeiros vários múltiplos de cada número.
2.  Passo 2. Procure múltiplos comuns às duas listas. Se não houver múltiplos comuns nas listas, escreva múltiplos adicionais para cada número.
3.  Passo 3. Procure o menor número que seja comum às duas listas.
4.  Passo 4. Esse número é o MMC.

### Exemplo 2.52

Encontre o MMC de 15 e 20 listando múltiplos.

#### Solução

Liste os primeiros vários múltiplos de 15 e de 20. Identifique o primeiro múltiplo comum.

\$\begin{array}{l}
{\text{15:}\ 15,30,45,\ 60,75,90,105,\text{120}} \\
{\text{20:}\ 20,40,\ 60,80,100,120,140,160}
\end{array}\$

O menor número que aparece nas duas listas é 60, então 60 é o mínimo múltiplo comum de 15 e 20.

Observe que 120 também está nas duas listas. Ele é um múltiplo comum, mas não é o mínimo múltiplo comum.

### Tente 2.103

Encontre o mínimo múltiplo comum (MMC) dos números dados: $9\ \text{e}\ 12$

### Tente 2.104

Encontre o mínimo múltiplo comum (MMC) dos números dados: $18\ \text{e}\ 24$

#### Método dos fatores primos

Outra maneira de encontrar o mínimo múltiplo comum de dois números é usar seus fatores primos. Vamos usar esse método para encontrar o MMC de 12 e 18.

Começamos encontrando a fatoração em primos de cada número.

$$
12 = 2 \cdot 2 \cdot 3 18 = 2 \cdot 3 \cdot 3
$$

Em seguida, escrevemos cada número como um produto de primos, alinhando os primos verticalmente quando possível.

$$
\begin{array}{l}
{12 = 2 \cdot 2 \cdot 3} \\
{18 = 2 \cdot  3 \cdot 3}
\end{array}
$$

Agora baixamos os primos de cada coluna. O MMC é o produto desses fatores.

Observe que os fatores primos de 12 e os fatores primos de 18 estão incluídos no MMC. Ao alinhar os primos comuns, cada fator primo comum é usado apenas uma vez. Isso garante que 36 seja o mínimo múltiplo comum.

### Como fazer

#### Encontrar o MMC usando o método dos fatores primos.

1.  Passo 1. Encontre a fatoração em primos de cada número.
2.  Passo 2. Escreva cada número como um produto de primos, alinhando os primos verticalmente quando possível.
3.  Passo 3. Baixe os primos de cada coluna.
4.  Passo 4. Multiplique os fatores para obter o MMC.

### Exemplo 2.53

Encontre o MMC de 15 e 18 usando o método dos fatores primos.

#### Solução

<table class="unnumbered unstyled" data-id="eip-id1168467200222" data-label="" data-summary="In the figure the prime factorization of 15 is written as the equation 15 equals 3 times 5. Next to that is the prime factorization of 18 written as the equation 2 times 3 times 3. Below that is the prime factorization equations of 15 and 18 written to align vertically with the equation for 15 above the equation for 18. These equations are written so that similar prime factors line up vertically. Below this is the prime factorization equations aligned vertically again with a horizontal line drawn under the prime factorization of 18. Below this line is the equation LCM equal to 2 times 3 times 3 times 5. Arrows are drawn down vertically from the prime factorization of 15 through the prime factorization of 18 ending at the LCM equation. Since there is no 2 in the prime factorization of 15, the first arrow starts at the 2 in the prime factorization of 18 and points down to the 2 in the LCM. The second arrow starts at the first 3 in the prime factorization of 15 and continues down through the first 3 in the prime factorization of 18. Ending with the first 3 in the LCM. Since there are no more three&#39;s in the prime factorization of 15, the next arrow starts at the second 3 in the prime factorization of 18 and points down to the second 3 in the LCM. Since there are no more factors in the prime factorization of 18, the last arrow starts at the 5 in the prime factorization of 15 and points down to through the empty space at the end of the prime factorization of 18 to the 5 in the LCM. The least common multiple of 15 and 18 is 2 times 3 times 3 times 5 which is 90." role="presentation">
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<tbody>
<tr>
<td>Escreva cada número como um produto de primos.</td>
<td></td>
</tr>
<tr>
<td>Escreva cada número como um produto de primos, alinhando os primos verticalmente quando possível.</td>
<td></td>
</tr>
<tr>
<td>Baixe os primos de cada coluna.</td>
<td></td>
</tr>
<tr>
<td>Multiplique os fatores para obter o MMC.</td>
<td>$MMC = 2 ⋅ 3 ⋅ 3 ⋅ 5$<br />
O MMC de 15 e 18 é 90.</td>
</tr>
</tbody>
</table>

### Tente 2.105

Encontre o MMC usando o método dos fatores primos. $15\ \text{e}\ 20$

### Tente 2.106

Encontre o MMC usando o método dos fatores primos. $15\ \text{e}\ 35$

### Exemplo 2.54

Encontre o MMC de 50 e 100 usando o método dos fatores primos.

#### Solução

<table class="unnumbered unstyled" data-id="eip-id1168466277374" data-label="" data-summary="In the figure the prime factorization of 50 is written as the equation 50 equals 2 times 5 times 5. Next to that is the prime factorization of 100 written as the equation 2 times 2 times 5 times 5. Below that is the prime factorization equations of 50 and 100 written to align vertically with the equation for 50 above the equation for 100. These equations are written so that similar prime factors line up vertically. Below this is the prime factorization equations aligned vertically again with a horizontal line drawn under the prime factorization of 100. Below this line is the equation LCM equal to 2 times 2 times 5 times 5. Arrows are drawn down vertically from the prime factorization of 50 through the prime factorization of 100 ending at the LCM equation. Since there is only one 2 in the prime factorization of 50, the first arrow starts at the first 2 in the prime factorization of 100 and points down to the first 2 in the LCM. The second arrow starts at the first 2 in the prime factorization of 50 and continues down through the second 2 in the prime factorization of 100. Ending with the second 2 in the LCM. The next arrow starts at the first 5 in the prime factorization of 50 and continues through the first 5 in the prime factorization of 100. Ending in the first 5 in the LCM. The last arrow starts at the second 5 in the prime factorization of 50 and continues through the second 5 in the prime factorization of 100. Ending in the second 5 in the LCM. The least common multiple of 50 and 100 is 2 times 2 times 5 times 5 which is 100." role="presentation">
<colgroup>
<col style="width: 50%" />
<col style="width: 50%" />
</colgroup>
<tbody>
<tr>
<td>Escreva a fatoração em primos de cada número.</td>
<td></td>
</tr>
<tr>
<td>Escreva cada número como um produto de primos, alinhando os primos verticalmente quando possível.</td>
<td></td>
</tr>
<tr>
<td>Baixe os primos de cada coluna.</td>
<td></td>
</tr>
<tr>
<td>Multiplique os fatores para obter o MMC.</td>
<td>$MMC = 2 ⋅ 2 ⋅ 5 ⋅ 5$<br />
O MMC de 50 e 100 é 100.</td>
</tr>
</tbody>
</table>

### Tente 2.107

Encontre o MMC usando o método dos fatores primos: 55,88

### Tente 2.108

Encontre o MMC usando o método dos fatores primos: 60,72
