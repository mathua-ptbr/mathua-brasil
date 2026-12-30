# Impossibilidade de comércio bilateral de Myerson-Satterthwaite

Myerson e Satterthwaite provaram que nenhum mecanismo pode simultaneamente alcançar comércio bilateral eficiente, compatibilidade de incentivos, racionalidade individual e equilíbrio orçamentário quando tanto o comprador quanto o vendedor têm informação privada e suas distribuições de valor se sobrepõem. O teorema identifica um trade-off fundamental na barganha bilateral e explica por que intermediários podem operar com déficit ou por que o comércio às vezes é ineficiente. É um pilar dos resultados de impossibilidade do desenho de mecanismos.

## Ganhos do comércio e excedente bilateral

Se um comprador avalia um objeto em $b$ e o custo de transferi-lo para um vendedor é $s$, o comércio cria excedente total
$$b-s$$
quando $b>s$. Por exemplo, com valor do comprador 240 e custo do vendedor 150, os ganhos totais do comércio são $240-150=90$. O comércio é eficiente exatamente quando $b>s$; quando $b<s$, transferir o objeto destrói valor. Qualquer preço de comércio viável deve estar entre o custo do vendedor e o valor do comprador para que ambas as partes ganhem.

## Preço, excedente do comprador e excedente do vendedor

Se o comércio ocorre a um preço $p$ com $s\le p\le b$, o excedente do comprador é $b-p$ e o excedente do vendedor é $p-s$. A soma deles é igual ao excedente total $b-s$. Por exemplo, com valor do comprador 240, custo do vendedor 150 e preço de comércio 190, o comprador recebe $240-190=50$ e o vendedor recebe $190-150=40$, somando 90. Alterar o preço redistribui o excedente, mas não altera os ganhos totais do comércio.

## Ganhos esperados sob valores privados uniformes

Suponha que o valor do comprador $b$ e o custo do vendedor $s$ sejam independentes e uniformes em $[0,V]$. O comércio eficiente ocorre quando $b>s$ e os ganhos esperados do comércio são
$$E[\max(b-s,0)]=\int_0^V\int_0^b (b-s)\frac{1}{V^2}\,ds\,db=\frac{V}{6}.$$
Por exemplo, com $V=180$, os ganhos esperados do comércio são $180/6=30$. O teorema de Myerson-Satterthwaite afirma que nenhum mecanismo compatível com incentivos, individualmente racional e com equilíbrio orçamentário pode realizar todos os ganhos positivos para todos os perfis de tipos quando as distribuições se sobrepõem com suporte completo. Qualquer mecanismo deve aceitar alguma ineficiência ou subsídios externos.

## Definição

No problema de comércio bilateral, um comprador tem valor privado $b\in[\underline b,\overline b]$ por um objeto e um vendedor tem custo privado $s\in[\underline s,\overline s]$. As distribuições de valor $F_b$ e $F_s$ têm densidades positivas em intervalos sobrepostos. Um mecanismo direto especifica uma probabilidade de comércio $q(b,s)\in[0,1]$ e pagamentos $t_b(b,s),t_s(b,s)$ satisfazendo equilíbrio orçamentário $t_b+t_s\le0$ (ou igualdade), racionalidade individual e compatibilidade de incentivos. O teorema de Myerson-Satterthwaite afirma que, se as distribuições se sobrepõem com suporte completo e não têm átomos, nenhum mecanismo desse tipo pode alcançar comércio eficiente $q(b,s)=1$ sempre que $b>s$, ao mesmo tempo equilibrando o orçamento e respeitando a racionalidade individual.

## Dedução

Integrando os ganhos totais sobre o triângulo $b>s$ para uniformes independentes em $[0,V]$, obtém-se
$$E[(b-s)^+]=2\int_{0<s<b<V}(b-s)\frac{1}{V^2}\,ds\,db=\frac{2}{V^2}\int_0^V\frac{b^2}{2}\,db=\frac{1}{V^2}\cdot\frac{V^3}{3}=\frac{V}{6}.$$
Para a impossibilidade, a compatibilidade de incentivos e a condição do envelope ligam a utilidade interina de cada tipo à probabilidade de alocação $q$: aumentar o comércio para alguns tipos força rendas informacionais para ambos os lados. O equilíbrio orçamentário exige que os pagamentos cubram essas rendas a partir do excedente realizado. Myerson e Satterthwaite calculam que, para suportes sobrepostos, o subsídio mínimo necessário para alcançar comércio eficiente é estritamente positivo em alguns perfis, ou que exigir equilíbrio orçamentário força $q=0$ em um conjunto de medida positiva onde $b>s$, de modo que a eficiência plena é impossível.

## Exemplo resolvido

O valor de um comprador é uniforme em $[0,120]$ e o custo de um vendedor é independente e uniforme em $[0,120]$. Os ganhos esperados do comércio são $120/6=20$. Se o comércio ocorresse a um preço fixo $p$, ele só aconteceria quando $b\ge p\ge s$, o que exclui comércios lucrativos com $b>s$ de um dos lados de $p$, de modo que o comércio a preço fixo nem sempre é eficiente. Um mecanismo direto poderia escolher uma probabilidade de comércio e pagamentos para extrair informação, mas o teorema da impossibilidade mostra que ele não pode realizar todos os ganhos positivos sempre que $b>s$, permanecendo ao mesmo tempo com equilíbrio orçamentário e compatível com incentivos para todos os tipos.

## Contraexemplo

Se as distribuições não se sobrepõem, a eficiência com equilíbrio orçamentário pode ser possível. Suponha que o valor do comprador seja uniforme em $[100,200]$ e o custo do vendedor seja uniforme em $[0,50]$, de modo que $b>s$ para todo perfil de tipos. Então um preço constante $p=75$ está estritamente entre todos os custos do vendedor e todos os valores do comprador, induzindo comércio eficiente com equilíbrio orçamentário e participação voluntária. A impossibilidade exige suportes sobrepostos, nos quais valores baixos do comprador e custos altos do vendedor tornam o comércio ineficiente, forçando o mecanismo a triar tipos.

### Erro comum

Os estudantes às vezes enunciam Myerson-Satterthwaite dizendo que nenhum comércio é possível ou que nenhum mecanismo existe. O teorema diz que nenhum mecanismo é simultaneamente eficiente, compatível com incentivos, individualmente racional e com equilíbrio orçamentário para todos os tipos quando os suportes se sobrepõem; o comércio ainda pode ocorrer, e os mecanismos podem ser eficientes se uma dessas condições for relaxada ou sustentada por subsídios.

## Conceitos relacionados

Esta aula se baseia em Valorações virtuais e leilões ótimos de Myerson e em mecanismos de Vickrey-Clarke-Groves.
