# Menus de triagem e seleção adversa

A seleção adversa surge quando um lado do mercado não consegue observar a qualidade e a composição dos tipos responde aos termos oferecidos. Os menus de triagem oferecem aos compradores ou seguradoras uma escolha de contratos projetados para separar os tipos. Em mercados de seguros e de trabalho, as restrições de autosseleção garantem que os tipos de alto risco ou de alta habilidade escolham o contrato destinado a eles em vez de imitar outro tipo.

## Qualidade esperada sob seleção adversa

Suponha que uma fração $p$ por cento das unidades seja de alta qualidade com valor $v_H$ e as unidades restantes sejam de baixa qualidade com valor $v_L$. Um comprador neutro ao risco avalia uma unidade aleatória em
$$E[v]=\frac{p}{100}v_H+\left(1-\frac{p}{100}\right)v_L.$$
Por exemplo, com $p=30$, $v_H=200$ e $v_L=80$, o valor esperado é $0,3(200)+0,7(80)=116$. Se os vendedores retirarem as unidades de alta qualidade quando o preço de mercado estiver abaixo de 200, a qualidade média cai, ilustrando o ciclo de retroalimentação dos limões.

## Menus de triagem e autosseleção

Um menu de triagem oferece pacotes com preços e quantidades ou franquias projetados de modo que cada tipo selecione o pacote a ele destinado. Um comprador que avalia um pacote em $v$ e paga o preço $p$ recebe excedente
$$u=v-p.$$
Por exemplo, se um tipo alto avalia um pacote de cobertura total em 220 e paga 170, seu excedente é 50. A compatibilidade de incentivos exige que o tipo alto prefira o pacote alto ao pacote baixo e que o tipo baixo prefira o pacote baixo ao pacote alto, o que é obtido ajustando-se franquias ou níveis de cobertura e preços.

## Fração mínima de alta qualidade para um valor-alvo

Se o comprador exige valor esperado de pelo menos $T$, a porcentagem mínima $p$ de unidades de alta qualidade resolve
$$\frac{p}{100}v_H+\left(1-\frac{p}{100}\right)v_L\ge T,$$
logo
$$p_{\min}=\frac{100(T-v_L)}{v_H-v_L}$$
arredondada para cima até uma porcentagem inteira. Por exemplo, com $v_H=180$, $v_L=60$ e $T=120$, o limiar é $100(60)/120=50$ por cento. Pelo menos metade das unidades deve ser de alta qualidade para que o valor esperado do comprador atinja 120. Se o mercado tiver apenas 30 por cento de unidades de alta qualidade, a negociação se desfaz nesse alvo.

## Definição

Em um problema de triagem com dois tipos $\theta\in\{H,L\}$ e valores $v_H\ge v_L$, um menu é um conjunto de contratos $\{(q_k,t_k)\}$ que especifica uma quantidade ou cobertura $q_k$ e uma transferência $t_k$. O tipo $\theta$ tem utilidade $v_\theta(q)-t$. Um menu é compatível com incentivos se cada tipo prefere o contrato a ele atribuído a qualquer outro contrato, e individualmente racional se cada tipo recebe pelo menos sua opção externa. A seleção adversa refere-se à dependência da distribuição de tipos entre os negociantes em relação aos termos contratuais oferecidos.

## Dedução

Para um pool linear de dois tipos com fração alta $p/100$, o valor esperado do comprador é a média ponderada dos valores dos tipos. Igualando essa média a um alvo $T$ e resolvendo para $p$, obtém-se a fração mínima. Para a triagem com dois contratos, escreva as restrições de incentivo do tipo alto e do tipo baixo:
$$v_H(q_H)-t_H\ge v_H(q_L)-t_L,\qquad v_L(q_L)-t_L\ge v_L(q_H)-t_H.$$
Somando-as, obtém-se $(v_H-v_L)(q_H-q_L)\ge0$, de modo que qualquer menu separador deve dar ao tipo alto pelo menos tanta quantidade quanto ao tipo baixo. O menu ótimo então fixa a quantidade do tipo alto em seu nível de primeira melhor e reduz a quantidade do tipo baixo para diminuir a renda informacional necessária para impedir que o tipo alto imite o baixo.

## Exemplo resolvido

Uma seguradora enfrenta candidatos com custo de sinistro 500 com probabilidade de 40 por cento e 100 com probabilidade de 60 por cento. O custo esperado por candidato é $0,4(500)+0,6(100)=260$. Se a seguradora cobrar um prêmio único igual a 260, os candidatos de alto risco custam exatamente 500 e os de baixo risco custam 100; os candidatos de baixo risco subsidiam os de alto risco. Um menu de triagem pode oferecer uma apólice com franquia alta a um prêmio menor, que os tipos de baixo risco selecionam, e uma apólice de cobertura total a um prêmio maior, que os tipos de alto risco selecionam, reduzindo o subsídio cruzado enquanto mantém a compatibilidade de incentivos.

## Contraexemplo

Um preço único igual ao custo médio da população pode desmoronar. Suponha que os vendedores de alta qualidade exijam pelo menos 180 e os de baixa qualidade exijam pelo menos 60, enquanto as qualidades alta e baixa sejam inicialmente igualmente prováveis, de modo que os compradores estejam dispostos a pagar o valor médio 120. Se o preço for 120, os vendedores de alta qualidade saem porque $120<180$, deixando apenas unidades de baixa qualidade no valor de 60. Os compradores então não pagarão 120, de modo que o mercado colapsa para o preço de baixa qualidade ou desaparece completamente.

### Erro comum

Os estudantes frequentemente calculam o valor esperado do comprador usando a fração do tipo alto, mas esquecem de verificar se o tipo alto quer vender ao preço resultante, ou ignoram a renda informacional ao projetar um menu. A triagem exige tanto a média bayesiana de valores quanto a compatibilidade de incentivos para cada tipo.

## Conceitos relacionados

Esta aula se baseia no equilíbrio de Nash bayesiano. Ela fornece a base para Risco moral e contratos de ação oculta.
