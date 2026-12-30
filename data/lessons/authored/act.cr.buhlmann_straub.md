# Credibilidade de Buhlmann-Straub ponderada por exposição

A credibilidade de Buhlmann-Straub generaliza a credibilidade de Buhlmann para riscos com exposições desiguais ou observações de precisões diferentes. A experiência de cada risco é ponderada pela sua exposição $m_i$, e o fator de credibilidade torna-se $Z_i=m_i/(m_i+k)$ com o mesmo parâmetro estrutural $k=\mathrm{EPV}/\mathrm{VHM}$. Isso torna a credibilidade aplicável a grupos de tamanhos diferentes, como apólices com diferentes anos de exposição ao risco ou contagens de sinistros, e fundamenta os sistemas modernos de tarifação por experiência.

## Fator de credibilidade ponderado por exposição

No modelo de Buhlmann-Straub, o risco $i$ tem exposição $m_i>0$ e média amostral $\bar X_i$ (por exemplo, total de sinistros dividido pela exposição). Condicional ao parâmetro de risco $\Theta_i$, a média da média ponderada por exposição é $\mu(\Theta_i)$ e sua variância é $v(\Theta_i)/m_i$. O fator de credibilidade para o risco $i$ é $Z_i=m_i/(m_i+k)$ com $k=\mathrm{EPV}/\mathrm{VHM}$. Com exposição $m=4$ e $k=6$, $Z=4/(4+6)=0,4$; dobrar a exposição para $m=8$ eleva $Z$ para $8/14=0,571429$ sem alterar $k$.

## Estimativa de credibilidade de Buhlmann-Straub

A estimativa de credibilidade de Buhlmann-Straub é $Z_i\bar X_i+(1-Z_i)\mu$. Com exposição $m=6$, $k=4$, média observada $\bar X=1.500$ e média coletiva $\mu=1.000$, o fator é $Z=6/10=0,6$ e a estimativa é $0,6(1.500)+0,4(1.000)=900+400=1.300$. Se o risco tem exposição maior mas a mesma média observada, sua estimativa se aproxima mais de $1.500$ porque sua própria experiência é mais precisa; se a exposição é pequena, a média coletiva predomina.

## Peso de credibilidade de exposição agregada

Grupos de risco com o mesmo $k$ estrutural podem ser combinados somando as exposições. Se o grupo 1 tem exposição $m_1=4$ e o grupo 2 tem exposição $m_2=6$, a exposição combinada é $m_1+m_2=10$, então o fator de credibilidade para o grupo combinado é $(m_1+m_2)/(m_1+m_2+k)$. Com $k=5$, isso é $10/15=0,666667$. Quando os grupos têm parâmetros de risco subjacentes diferentes, combiná-los é apropriado apenas se forem vistos como um único risco ou se a média combinada for calculada ponderada pela exposição e tratada como um único período de experiência. O parâmetro estrutural $k=\mathrm{EPV}/\mathrm{VHM}$ tem o mesmo significado que na credibilidade de Buhlmann, onde $\mathrm{EPV}=\mathrm{E}[v(\Theta)]$ é a variância esperada do processo por unidade de exposição e $\mathrm{VHM}=\operatorname{Var}(\mu(\Theta))$ é a variância das médias hipotéticas. Na tarifação por experiência, $m_i$ é frequentemente o número de sinistros ou a quantidade de exposição, e a estimativa encolhe a média observada de cada risco em direção à média coletiva por uma quantidade controlada por $k$.

## Definição e notação

Para o risco $i$ com exposição $m_i>0$ e média amostral ponderada por exposição $\bar X_i$, o fator de credibilidade de Buhlmann-Straub é $Z_i=m_i/(m_i+k)$ onde $k=\mathrm{EPV}/\mathrm{VHM}$ com $\mathrm{EPV}=\mathrm{E}[v(\Theta)]$ e $\mathrm{VHM}=\operatorname{Var}(\mu(\Theta))$. A estimativa de credibilidade é $Z_i\bar X_i+(1-Z_i)\mu$, onde $\mu=\mathrm{E}[\mu(\Theta)]$ é a média coletiva. Para uma exposição combinada $m_1+m_2$ de grupos que compartilham o mesmo parâmetro de risco, o fator combinado é $(m_1+m_2)/(m_1+m_2+k)$. As exposições devem ser positivas e $\mathrm{VHM}>0$ para que $k$ seja finito.

## Hipóteses e escopo

- Condicional ao parâmetro de risco $\Theta_i$, as observações que contribuem para a média do risco $i$ são independentes com média $\mu(\Theta_i)$ e variância $v(\Theta_i)$ por unidade de exposição.
- A exposição $m_i$ é proporcional à precisão da média observada do risco, de modo que a variância efetiva de $\bar X_i$ é $v(\Theta_i)/m_i$.
- Os parâmetros de risco são sorteios permutáveis entre o coletivo com segundos momentos finitos e $\mathrm{VHM}>0$.
- O parâmetro estrutural $k$ é comum entre os riscos do grupo de comparação; se $k$ difere entre grupos, os fatores de credibilidade devem usar o $k$ apropriado de cada grupo.

## Dedução

Considere o estimador linear $Z\bar X_i+(1-Z)\mu$ para o risco $i$ com exposição $m_i$. Condicional a $\Theta_i$, $\mathrm{Var}(\bar X_i\mid\Theta_i)=v(\Theta_i)/m_i$. O erro quadrático médio se decompõe em $Z^2\mathrm{E}[v(\Theta_i)]/m_i+(1-Z)^2\mathrm{VHM}$ pelo mesmo argumento da credibilidade de Buhlmann. Derivando em relação a $Z$ obtém-se $2Z\mathrm{EPV}/m_i-2(1-Z)\mathrm{VHM}=0$, logo $Z(\mathrm{EPV}/m_i+\mathrm{VHM})=\mathrm{VHM}$, portanto $Z=m_i\mathrm{VHM}/(m_i\mathrm{VHM}+\mathrm{EPV})=m_i/(m_i+\mathrm{EPV}/\mathrm{VHM})=m_i/(m_i+k)$. Combinar exposições de grupos com o mesmo parâmetro de risco soma as exposições porque as médias condicionais são ponderadas pela precisão, resultando no fator combinado $(m_1+m_2)/(m_1+m_2+k)$.

## Exemplo resolvido

Tome exposição $m=6$, parâmetro estrutural $k=4$, média observada $\bar X=1.500$ e média coletiva $\mu=1.000$. O fator de credibilidade é $Z=6/(6+4)=0,6$, e a estimativa é $0,6(1.500)+0,4(1.000)=900+400=1.300$. Com exposição $m=4$ e $k=6$, $Z=4/(4+6)=0,4$. Para dois grupos com exposições $m_1=4$ e $m_2=6$ e $k=5$, a exposição combinada é 10 e o fator combinado é $10/(10+5)=10/15=0,666667$. Se $k$ é calculado a partir de $\mathrm{EPV}=300$ e $\mathrm{VHM}=150$, então $k=2$, e com $m=6$ o fator é $6/8=0,75$.

## Contraexemplo

Se as exposições $m_i$ não são proporcionais à precisão, os fatores de Buhlmann-Straub ponderam mal os dados. Por exemplo, suponha que o risco A tenha $m=100$ apólices, mas sua média observada se baseie em apenas um sinistro grande, enquanto o risco B tenha $m=10$ apólices com experiência estável; tratar $m$ como precisão superestima a credibilidade de A. Outra falha é aplicar a fórmula de Buhlmann-Straub com um $k$ estimado sob uma unidade de exposição diferente: se $k$ está em apólices-ano mas $m_i$ está em número de sinistros, as unidades são inconsistentes e $Z$ não tem significado. Por fim, se $\mathrm{VHM}=0$, então $k$ é infinito e $Z=0$ para toda exposição finita, de modo que toda a credibilidade desaparece.

## Erro comum

Um erro comum é usar $Z=m/(m+k)$ mas calcular a média observada como total de sinistros sem dividir pela exposição; então a estimativa mistura uma contagem de sinistros com uma frequência média e tem escala errada. Outro erro é fazer a média dos fatores de credibilidade entre grupos em vez de usar o fator baseado na exposição de cada grupo. Os estudantes também transportam a média amostral não ponderada $n$ de Buhlmann para Buhlmann-Straub; ali $n$ é substituído pela exposição $m$, e para um risco com médias anuais de exposições diferentes a média geral correta pondera cada ano pela sua exposição.

## Conceitos relacionados

Esta aula se baseia na credibilidade linear empírica de Bayes de Buhlmann. Ela sustenta aplicações posteriores de agregação de risco e capital no domínio.
