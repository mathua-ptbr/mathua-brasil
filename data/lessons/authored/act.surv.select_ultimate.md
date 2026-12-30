# Tábuas de mortalidade seletas e finais

As tábuas de mortalidade seletas e finais reconhecem que vidas recentemente subscritas apresentam mortalidade menor do que vidas da mesma idade que foram seguradas anos antes. Uma tábua seleta indexa a mortalidade tanto pela idade atual quanto pela duração da apólice durante um período seletivo inicial, após o qual a mortalidade depende apenas da idade alcançada. Essa estrutura é central para a precificação de novas apólices, pois a seleção de subscrição se atenua ao longo do tempo.

## Mortalidade seleta por duração da apólice

Em uma tábua seleta e final com período seletivo $r$, a probabilidade de morte em um ano é escrita $q_{[x]+s}$ para $0\le s<r$, onde $[x]$ denota a idade de emissão e $s$ denota a duração desde a seleção. Após $r$ anos, a taxa é $q_{x+r}$, a taxa final que depende apenas da idade alcançada $x+r$. Por exemplo, com um período seletivo de dois anos e idade de seleção 50, a sequência para as durações $s=0$ e $s=1$ usa $q_{[50]}$ e $q_{[50]+1}$, e a partir da duração 2 em diante a taxa é $q_{52}$, independentemente de quando a vida foi selecionada. Essa dependência da duração captura o efeito da subscrição médica.

## Probabilidade de sobrevivência no período seletivo

A sobrevivência ao longo do período seletivo multiplica os fatores de sobrevivência seletos. Com um período seletivo de dois anos, a probabilidade de que uma vida recém-selecionada com idade 50 sobreviva dois anos é $(1-q_{[50]})(1-q_{[50]+1})$. Se o período seletivo for mais curto que o horizonte, os anos subsequentes usam as taxas finais. Para o horizonte de três anos, a sobrevivência é $(1-q_{[50]})(1-q_{[50]+1})(1-q_{52})$. De modo mais geral, para um período seletivo de $r$ anos, a sobrevivência até a duração $t\le r$ é $\prod_{s=0}^{t-1}(1-q_{[x]+s})$, e a sobrevivência além de $r$ acrescenta os fatores finais $\prod_{j=r}^{t-1}(1-q_{x+j})$.

## Transição da mortalidade seleta para a final

A mortalidade seleta é geralmente menor que a mortalidade final na mesma idade alcançada, de modo que ignorar o período seletivo superestima os sinistros e prêmios iniciais. Suponha $q_{[50]}=0,002$, $q_{[50]+1}=0,003$ e a taxa final na idade 52 seja $q_{52}=0,006$. Uma vida recém-selecionada de 50 anos tem mortalidade no primeiro ano de 0,002, enquanto uma vida que foi selecionada antes e alcançou a idade 50 usaria $q_{50}$ da coluna final, tipicamente maior. A diferença entre as taxas seletas e finais diminui à medida que a duração se aproxima de $r$, e muitas tábuas igualam a taxa seleta final à taxa final na idade alcançada para evitar um salto.

## Definição e notação

Uma tábua de vida seleta e final com período seletivo $r\ge1$ atribui probabilidades de morte em um ano $q_{[x]+s}$ a uma vida selecionada na idade $x$ na duração $s=0,1,\dots,r-1$, e atribui probabilidades finais $q_{x+s}$ para a duração $s\ge r$. A sobrevivência desde a seleção ao longo de um número inteiro de anos é o produto dos fatores de sobrevivência anuais aplicáveis $(1-q)$ ao longo do caminho das idades alcançadas. A tábua é definida apenas quando todas as probabilidades listadas estão em $[0,1]$, e a notação distingue $q_{[x]+s}$ da taxa final $q_{x+s}$.

## Hipóteses e escopo

- O período seletivo tem comprimento inteiro fixo $r$, e todas as durações além de $r$ usam taxas finais indexadas apenas pela idade alcançada.
- As taxas para durações diferentes são probabilidades anuais condicionadas à sobrevivência ao início daquele ano de apólice.
- A seleção de subscrição afeta a mortalidade apenas por meio das taxas dependentes da duração; nenhuma variável de fragilidade separada é carregada.
- Quando $s=r$, a designação seleta termina, então $q_{[x]+r}$ não é usada; aplica-se a taxa final $q_{x+r}$.

## Dedução

Para cada ano de cobertura, sobreviver até a duração $s$ significa sobreviver a uma probabilidade de morte de Bernoulli $q_{[x]+s}$, independentemente no sentido das probabilidades condicionais anuais. Assim, a sobrevivência ao longo de $t$ durações é o produto $\prod_{s=0}^{t-1}(1-q_{[x]+s})$ quando $t\le r$. Para $t>r$, divida o produto na duração $r$: os primeiros $r$ fatores usam taxas seletas e os fatores restantes usam as taxas finais $q_{x+j}$ para as idades alcançadas $x+j$. Como as probabilidades são condicionais a estar vivo em cada duração, a regra da multiplicação da probabilidade condicional justifica multiplicar os fatores. O complemento do produto fornece a probabilidade de morrer dentro do horizonte.

## Exemplo resolvido

Use uma tábua seleta de dois anos com $q_{[50]}=0,002$, $q_{[50]+1}=0,003$ e final $q_{52}=0,006$. A sobrevivência ao longo do período seletivo de dois anos é $(1-0,002)(1-0,003)=0,998(0,997)=0,995006$. A sobrevivência por três anos desde a seleção é $0,995006(1-0,006)=0,995006(0,994)=0,989036$. Portanto, a probabilidade de morte em três anos é $1-0,989036=0,010964$. Em comparação, se a vida fosse precificada com uma taxa constante igual à final $q_{52}=0,006$ para todos os três anos, a sobrevivência seria $0,994^3=0,982108$, subestimando a sobrevivência em cerca de 0,0069.

## Contraexemplo

Usar a taxa final $q_x$ para uma vida recém-selecionada ignora o efeito da subscrição e viola a regra de indexação da tábua. Por exemplo, se a taxa final na idade 50 é $q_{50}=0,005$ enquanto a taxa seleta é $q_{[50]}=0,002$, então substituir o valor final superestima a mortalidade no primeiro ano por um fator de 2,5. Por outro lado, tratar a taxa seleta como permanente além do período seletivo subestima a mortalidade posterior: usar $q_{[50]}=0,002$ para a idade 52 em vez de $q_{52}=0,006$ daria sobrevivência de três anos $0,998^3=0,994012$ em vez de 0,989036. Ambos os erros vêm de aplicar uma taxa fora do par idade e duração no qual a tábua a define.

## Erro comum

Um erro comum de notação é escrever $q_{[x+1]}$ quando se quer dizer $q_{[x]+1}$. Os colchetes em torno da idade de emissão indicam que a seleção ocorreu na idade $x$, enquanto a duração $s$ fica fora do colchete; $q_{[x+1]}$ significaria uma vida selecionada na idade $x+1$ com duração zero, uma célula diferente da tábua. Um segundo erro é misturar probabilidades seletas e finais dentro do mesmo ano, por exemplo usando tanto $q_{[50]+1}$ quanto $q_{51}$ no segundo ano; exatamente uma taxa se aplica a cada ano de apólice.

## Conceitos relacionados

Esta aula baseia-se em Tábuas de vida e contagens de sobrevivência com raiz. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
