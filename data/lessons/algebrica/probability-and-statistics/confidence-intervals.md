> Conteúdo adaptado de [Algebrica](https://algebrica.org/confidence-intervals/), CC BY-NC 4.0

## Estimação pontual

Quando nos baseamos em uma amostra para aprender algo sobre um parâmetro populacional desconhecido, digamos a [média](<../introduction-to-the-mean/>) \( \mu \), um primeiro passo natural é usar um estimador pontual. Na prática, isso significa escolher uma estatística \( \hat{\theta} \) calculada a partir dos dados e esperar que ela capture, de maneira razoável, o valor do parâmetro que estamos tentando estimar. Uma propriedade de um bom estimador é a não tendenciosidade: em média, considerando todas as amostras possíveis que poderíamos ter extraído, o estimador deve acertar o alvo correto. Formalmente, esse requisito é escrito como: \[\mu_{\hat{\theta}} = E(\hat{\theta}) = \theta \] o que significa que a [distribuição amostral](<../sampling-distributions/>) de \( \hat{\theta} \) está centrada exatamente no parâmetro verdadeiro.


É claro que estar centrado no valor correto não significa que toda estimativa individual será perfeita. Cada amostra carrega sua própria variabilidade, e isso inevitavelmente se propaga para o estimador. O grau dessa flutuação é descrito pela [variância](<../variance/>) amostral \[\operatorname{Var}(\hat{\theta}) \] que quantifica o quanto o estimador tende a se deslocar de uma amostra para outra. Por exemplo, ao estimar uma média populacional, a média amostral \( \bar{X} \) tem as propriedades  
\[E(\bar{X})=\mu \quad \operatorname{Var}(\bar{X})=\frac{\sigma^{2}}{n} \] de modo que sua precisão melhora naturalmente à medida que o tamanho da amostra \( n \) cresce. Uma consequência natural dessa variabilidade é que qualquer estimativa pontual geralmente difere do parâmetro verdadeiro por alguma quantidade. Essa diferença costuma ser chamada de erro de estimação e pode ser escrita formalmente como  
\[\delta = \hat{\theta} - \theta \] Como amostras diferentes levam a valores diferentes de \( \hat{\theta} \), o erro de estimação é ele próprio uma quantidade aleatória. Embora não possamos eliminar esse erro \(\delta\), podemos estudar seu comportamento, quantificar o quão grande ele provavelmente será e projetar estimadores cuja variabilidade seja a menor possível.


Apesar disso, continua bastante improvável que o valor específico de \( \hat{\theta} \) obtido a partir de uma única amostra coincida exatamente com o parâmetro verdadeiro. Cada amostra é apenas um entre muitos instantâneos possíveis da população, cada um com suas próprias peculiaridades e aleatoriedade. Essa variação inevitável de amostra para amostra é precisamente a razão pela qual os estatísticos frequentemente vão além das estimativas pontuais. Para transmitir a incerteza de forma mais fiel e transparente, torna-se essencial complementar qualquer estimativa pontual com um intervalo de valores plausíveis, princípio que está na base dos **intervalos de confiança**.

##### Todas essas considerações ocorrem no âmbito das [distribuições amostrais](https://algebrica.org/sampling-distributions/). Amostras diferentes extraídas da mesma população podem produzir resultados diferentes, e examinar a distribuição de uma estatística em todas essas amostras nos ajuda a entender sua variabilidade e a incerteza envolvida ao inferir parâmetros populacionais a partir de dados amostrais.

## Estimação por intervalo

Como uma estimativa pontual quase nunca coincidirá exatamente com o valor verdadeiro de um parâmetro populacional, muitas vezes é mais significativo relatar um intervalo de valores dentro do qual o parâmetro provavelmente se encontra. Isso leva à ideia de _estimação por intervalo_. A intuição é simples: em vez de nos comprometermos com um único número, usamos as informações da amostra para construir dois limites que enquadram o parâmetro. Em forma simbólica, escrevemos  
\[\hat{\theta}_{L} < \theta < \hat{\theta}_{U} \] onde \( \hat{\theta}_{L} \) e \( \hat{\theta}_{U} \) representam os limites inferior e superior derivados dos dados. Dessa forma, a estimativa reconhece a incerteza inerente à amostragem e fornece um intervalo realista de valores plausíveis para o parâmetro populacional, como a média \( \mu \). O intervalo também pode ser interpretado como fornecendo limites para o erro de estimação: o desvio \( \delta = \hat{\theta} - \theta \) fica confinado entre os limites inferior e superior, garantindo que o erro não possa exceder o intervalo especificado.


Para tornar essa ideia mais precisa, é útil lembrar que o intervalo é construído a partir da amostra. Isso significa que seus extremos, \( \hat{\theta}_{L} \) e \( \hat{\theta}_{U} \), mudam de uma amostra para outra, assim como qualquer estatística. Como resultado, o intervalo não é fixo, mas a cada nova amostra extraída obteríamos um par de limites ligeiramente diferente.

O que podemos considerar é a probabilidade de que o intervalo construído a partir da amostra contenha o parâmetro verdadeiro \( \theta \). Essa probabilidade é chamada de nível de confiança e é escrita como: \[P\\!\left( \hat{\theta}_{L} < \theta < \hat{\theta}_{U} \right) = 1 - \alpha \] Em termos mais simples, se repetíssemos o processo de amostragem muitas vezes, aproximadamente uma fração \( 1 - \alpha \) dos intervalos que calculamos conseguiria capturar o valor real do parâmetro. Em resumo:

  * O intervalo \(\hat{\theta}_{L} < \theta < \hat{\theta}_{U}\) define o intervalo de confiança de \(100(1-\alpha)%\).
  * A quantidade \(1 - \alpha\) é o nível de confiança.
  * Os limites \( \hat{\theta}_{L} \) e \( \hat{\theta}_{U} \) são os limites inferior e superior de confiança.


Na prática, o valor de \( \alpha \) costuma ser escolhido de modo que o nível de confiança \( 1 - \alpha \) fique entre 95% e 99%. Esses níveis estabelecem um equilíbrio entre ter um intervalo suficientemente estreito para ser informativo e suficientemente amplo para capturar o parâmetro verdadeiro com alta probabilidade. À medida que o nível de confiança aumenta, o intervalo necessariamente se amplia, refletindo o fato de que um intervalo mais amplo oferece maior chance de conter o parâmetro desconhecido.

## Estimação por intervalo da média com \(\sigma\) conhecido

Considere o problema de estimar a média populacional construindo um intervalo a partir de uma única amostra extraída de uma população com distribuição normal e \(sigma\) conhecido. Nesse contexto, um intervalo de confiança para a média \( \mu \) pode ser obtido usando o [Teorema Central do Limite](<../normal-distribution/>) e o fato de que a média amostral padronizada segue a [distribuição normal padrão](<../normal-distribution/>). Esses resultados descrevem o comportamento da distribuição amostral de \( \bar{X} \) e tornam possível quantificar a incerteza associada à estimativa.

Para construir o intervalo de confiança, introduzimos a variável padronizada  
\[Z = \frac{\bar{X} - \mu}{\sigma / \sqrt{n}} \]  
que segue a distribuição normal padrão quando a variância populacional \( \sigma^{2} \) é conhecida. Usando essa variável, construímos um intervalo que captura a porção central da distribuição:

\[P\\!\left( -z_{\alpha/2} < Z < z_{\alpha/2} \right) = 1 - \alpha \]

onde \( z_{\alpha/2} \) é o valor crítico tal que a área nas duas caudas da curva normal padrão soma \( \alpha \), e cada cauda individualmente responde por \( \alpha/2 \). Em outras palavras, \( z_{\alpha/2} \) é escolhido de modo que a área à sua direita sob a densidade normal padrão seja exatamente \( \alpha/2 \).

![Intervalos de confiança.](/diagrams/algebrica/confidence-intervals.png)

Para isolar a média populacional \( \mu \), substituímos a expressão de \( Z \) na afirmação de probabilidade acima, obtendo:

\[P\\!\left( -z_{\alpha/2} < \frac{\bar{X} - \mu}{\sigma / \sqrt{n}} < z_{\alpha/2} \right) = 1 - \alpha \]

Isolando o parâmetro \( \mu \) dentro da [inequação](<../linear-inequalities/>), obtemos uma expressão que descreve diretamente o intervalo de valores plausíveis para a média populacional. Resolvendo para \( \mu \), obtemos:

\[P!\left( \bar{X} - z_{\alpha/2},\frac{\sigma}{\sqrt{n}} \;<\; \mu \;<\; \bar{X} + z_{\alpha/2}\,\frac{\sigma}{\sqrt{n}} \right) = 1 - \alpha \]

que representa o intervalo de confiança de \( 100(1-\alpha)% \) para a média.


Um intervalo de confiança com nível \(100(1-\alpha)%\) oferece uma medida quantitativa da confiabilidade de uma estimativa pontual. Se a média verdadeira \( \mu \) estivesse posicionada exatamente no ponto médio do intervalo, então \( \bar{X} \) coincidiria com \( \mu \) e nenhum erro de estimação surgiria. Em geral, porém, a média amostral não coincidirá perfeitamente com a média populacional, e a estimativa resultante inevitavelmente se desvia do valor verdadeiro.

Esse desvio pode ser descrito pela diferença absoluta \( |\bar{X} - \mu| \) e, com probabilidade \( 1-\alpha \), o erro é limitado superiormente por: \[z_{\alpha/2}\,\frac{\sigma}{\sqrt{n}} \]

Um equívoco comum é pensar que um intervalo de confiança de 95% significa que há 95% de chance de \( \mu \) estar dentro desse intervalo. Essa não é a interpretação correta. O valor verdadeiro \( \mu \) é fixo, ele não se move e não tem uma probabilidade associada a ele. O que realmente muda de amostra para amostra é o próprio intervalo.

Se fôssemos coletar muitas amostras e construir um novo intervalo a cada vez, cerca de 95% desses intervalos incluiriam a média verdadeira. Portanto, o 95% refere-se a quão bem o método funciona no longo prazo, e não à chance de \( \mu \) estar no intervalo específico que obtivemos a partir de nossa única amostra.

## Tamanho da amostra

Uma questão prática que frequentemente surge ao trabalhar com estimação por intervalo é quão grande a amostra precisa ser para manter o erro de estimação abaixo de um limite escolhido \( \delta \). Em outras palavras, queremos um tamanho de amostra que nos permita ter confiança, no nível \(100(1-\alpha)%\), de que a diferença entre a média amostral e a média populacional verdadeira não excederá \( \delta \).

Essa fórmula se aplica especificamente ao caso em que o desvio padrão populacional \( \sigma \) é conhecido. Sob essa suposição, o tamanho mínimo de amostra necessário é:

\[n = \left( \frac{z_{\alpha/2}\,\sigma}{\delta} \right)^{2} \]

## Exemplo

Uma empresa testa a duração da bateria de um novo modelo de smartphone. A partir de uma amostra de 25 aparelhos, a duração média registrada da bateria é \(\bar{x} = 11,8\) horas. Suponha que estudos anteriores indiquem um desvio padrão populacional conhecido de \(\sigma = 1,5\) horas.

  * Calcule o intervalo de confiança de 95% para a duração média verdadeira da bateria \( \mu \).
  * Determine quão grande a amostra deve ser para garantir, com 95% de confiança, que o erro de estimação não exceda \( \delta = 0,20 \) horas.


Estamos lidando com um exemplo padrão no qual a tarefa é determinar um intervalo de confiança para uma amostra extraída de uma população com variância conhecida. Como o desvio padrão populacional \( \sigma \) é conhecido, usamos a distribuição normal padrão. Para um nível de confiança de 95%, o valor crítico é:

\[z_{0{,}025} = 1{,}96 \]

###### O valor 1,96 é obtido da [tabela Z normal padrão](<../standard-normal-z-table/>).


Para construir o intervalo, primeiro calculamos o erro padrão da média amostral, que mede o quanto \( \bar{X} \) deve variar de amostra para amostra. Usando o desvio padrão populacional conhecido, obtemos: \[\frac{\sigma}{\sqrt{n}} = \frac{1{,}5}{\sqrt{25}} = \frac{1{,}5}{5} = 0{,}30 \]

Em seguida, determinamos a margem de erro multiplicando o erro padrão pelo valor crítico \( z_{0{,}025} = 1{,}96 \): \[1{,}96 \times 0{,}30 = 0{,}588 \]

Isso fornece a semi-largura do intervalo de confiança. Portanto, o intervalo de confiança de 95% para a média populacional \( \mu \) é \(11,8 \pm 0,588\), o que corresponde ao intervalo \((11,212,\; 12,388)\).


Usando a fórmula padrão para o tamanho da amostra quando o desvio padrão populacional é conhecido, escrevemos: \[n = \left( \frac{z_{\alpha/2},\sigma}{\delta} \right)^{2} \]

Agora substituímos os valores numéricos na expressão: \[n = \left( \frac{1{,}96 \times 1{,}5}{0{,}20} \right)^{2} = \left( \frac{2{,}94}{0{,}20} \right)^{2} = 216{,}09 \]

Como o tamanho da amostra deve ser um [número inteiro](<../integers/>) e sempre arredondamos para cima para preservar o nível de confiança desejado, o tamanho de amostra necessário é \( n = 217 \).

Em resumo, os dois resultados que obtemos são:

  * Intervalo de confiança de 95% para a média \((11,212,\; 12,388)\).
  * Tamanho de amostra necessário para um erro de \( \delta = 0,20 \) é \(n = 217\).
