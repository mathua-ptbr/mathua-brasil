# Tensão plana, deformação plana e função de tensão de Airy

Tensão plana e deformação plana reduzem a elasticidade tridimensional a problemas bidimensionais ao anular uma família de componentes de tensão ou de deformação. Na ausência de forças de corpo, o equilíbrio em um corpo elástico plano é satisfeito identicamente por tensões obtidas de uma função de tensão de Airy por meio de derivadas segundas. A compatibilidade então exige que a função de Airy seja biharmônica, de modo que problemas elásticos planos se reduzem a uma única equação diferencial parcial escalar de quarta ordem com condições de contorno sobre tração ou deslocamento.

## Função de tensão de Airy e componentes de tensão

Na elasticidade plana sem forças de corpo, defina as tensões a partir de uma função de Airy $\phi(x,y)$ por
$$\sigma_{xx} = \partial_{yy}\phi,\qquad \sigma_{yy} = \partial_{xx}\phi,\qquad \sigma_{xy} = -\partial_{xy}\phi.$$
Estas satisfazem automaticamente $\partial_x\sigma_{xx} + \partial_y\sigma_{xy} = 0$ e $\partial_x\sigma_{xy} + \partial_y\sigma_{yy} = 0$. Para $\phi = ax^2y + bxy^2$ com $a = 10\text{ N/m}^3$ e $b = 20\text{ N/m}^3$, $\sigma_{xy} = -(2ax + 2by)$. Em $x = 2\text{ m}$ e $y = 1\text{ m}$, $\sigma_{xy} = -2[(10)(2) + (20)(1)] = -80\text{ Pa}$. O polinômio tem unidades N/m³, de modo que seus produtos quadráticos com as coordenadas resultam em tensão em Pa.

## Condição biharmônica para a tensão de Airy

A compatibilidade das deformações obtidas da lei de Hooke isotrópica e das tensões de Airy exige $\nabla^4\phi = 0$ quando as forças de corpo são conservativas e ausentes. Para $\phi = ax^4 + bx^2y^2 + cy^4$, as derivadas quartas dão
$$\nabla^4\phi = 24a + 8b + 24c.$$
Com $a = 1$, $b = -2$ e $c = 0,5$ em unidades consistentes, $\nabla^4\phi = 24 - 16 + 12 = 20\text{ N/m}^4$. Um polinômio não biharmônico não pode ser uma função de Airy para um campo de tensão elástica plano compatível, a menos que uma força de corpo ou deformação térmica forneça o termo fonte ausente. Polinômios biharmônicos como $ax^3$ e $ay^3$ geram estados de tensão de flexão simples e cisalhamento puro.

## Módulo efetivo em tensão plana versus deformação plana

A tensão plana assume $\sigma_{zz} = 0$ e é apropriada para placas finas; a deformação plana assume $\varepsilon_{zz} = 0$ e se aplica a corpos longos restringidos ao longo de z. A resposta constitutiva no plano em deformação plana usa o módulo efetivo
$$E' = \frac{E}{1-\nu^2},$$
que é maior que $E$ porque a expansão fora do plano é suprimida. Para $E = 200\text{ GPa}$ e $\nu = 0,30$, $E' = 200/(1 - 0,09) = 219,78\text{ GPa}$. Em tensão plana, a mesma relação no plano usa $E$ diretamente. O coeficiente de Poisson também é modificado em deformação plana para $\nu' = \nu/(1-\nu)$ em certas formulações transformadas, de modo que as duas idealizações não são intercambiáveis.

## Definições e equações governantes

Em um corpo elástico plano sem forças de corpo, o equilíbrio exige $\partial_x\sigma_{xx} + \partial_y\sigma_{xy} = 0$ e $\partial_x\sigma_{xy} + \partial_y\sigma_{yy} = 0$. Definir uma função de Airy $\phi$ com $\sigma_{xx} = \phi_{yy}$, $\sigma_{yy} = \phi_{xx}$ e $\sigma_{xy} = -\phi_{xy}$ satisfaz ambas as equações identicamente, pois as derivadas parciais terceiras mistas comutam. A lei tensão-deformação elástica isotrópica com tensão plana ($\sigma_{zz}=0$) ou deformação plana ($\varepsilon_{zz}=0$) expressa as deformações em termos das tensões de Airy. Substituindo essas deformações na condição de compatibilidade plana $\varepsilon_{xx,yy} + \varepsilon_{yy,xx} = 2\varepsilon_{xy,xy}$ obtém-se $\nabla^4\phi = 0$ tanto para tensão plana quanto para deformação plana na ausência de forças de corpo, porque o fator que multiplica as derivadas quartas é uma constante isotrópica não nula. Assim, a formulação de Airy unifica tensão plana e deformação plana no nível da equação governante; as condições de contorno e a relação entre tensões e deformação fora do plano diferem. Em coordenadas polares, o mesmo operador é $\nabla^4\phi = (\partial_{rr} + r^{-1}\partial_r + r^{-2}\partial_{\theta\theta})^2\phi = 0$, o que fornece as soluções de Michell e Flamant para discos e cunhas.

## Dedução

Derive $\phi$ duas vezes em relação a y para $\sigma_{xx}$, duas vezes em relação a x para $\sigma_{yy}$ e uma vez em cada variável com sinal negativo para $\sigma_{xy}$. Então $\partial_x\sigma_{xx} + \partial_y\sigma_{xy} = \phi_{yyx} - \phi_{xyy} = 0$ e $\partial_x\sigma_{xy} + \partial_y\sigma_{yy} = -\phi_{xyx} + \phi_{xxy} = 0$. Para o polinômio quártico $\phi = ax^4 + bx^2y^2 + cy^4$, calcule $\phi_{xxxx} = 24a$, $\phi_{xxyy} = 4b$ e $\phi_{yyyy} = 24c$, de modo que $\nabla^4\phi = 24a + 8b + 24c$ após agrupar o termo misto com fator dois. A deformação plana tem $\varepsilon_{zz} = 0$, e a lei de Hooke dá $\sigma_{zz} = \nu(\sigma_{xx}+\sigma_{yy})$, de modo que as deformações no plano são $\varepsilon_{xx} = [(1-\nu^2)/E]\sigma_{xx} - [\nu(1+\nu)/E]\sigma_{yy}$; invertendo, obtém-se um módulo efetivo no plano $E/(1-\nu^2)$. A tensão plana tem $\sigma_{zz} = 0$ e $\varepsilon_{xx} = (\sigma_{xx}-\nu\sigma_{yy})/E$.

## Exemplo resolvido

Uma função de Airy é $\phi = 10x^2y + 20xy^2$ com coeficientes em N/m³. Encontre $\sigma_{xy}$ em $(2,1)\text{ m}$ e o resíduo biharmônico para $\phi = x^4 - 2x^2y^2 + 0,5y^4$. Em seguida, encontre o módulo efetivo em deformação plana para $E = 200\text{ GPa}$, $\nu = 0,30$.
1. Derivada mista: $\sigma_{xy} = -\partial_{xy}\phi = -(20x + 40y)$, em $(2,1)$ isto é $-80\text{ Pa}$.
2. Resíduo biharmônico: $\nabla^4\phi = 24(1) + 8(-2) + 24(0,5) = 24 - 16 + 12 = 20\text{ N/m}^4$.
3. Módulo em deformação plana: $E' = 200/(1 - 0,09) = 219,78\text{ GPa}$.
Um resíduo biharmônico não nulo no Passo 2 significa que aquele polinômio quártico não é admissível como função de tensão de Airy sem termos fonte adicionais.

## Contraexemplo

Um estudante toma $\phi = x^2 + y^2$ e afirma que ela resolve a elasticidade plana porque suas tensões $\sigma_{xx} = 2$, $\sigma_{yy} = 2$ são constantes e satisfazem o equilíbrio. O equilíbrio é satisfeito, mas $\nabla^4\phi = 0$ porque as derivadas quartas de uma quadrática se anulam, de modo que este polinômio biharmônico é de fato admissível e corresponde a tração equibiaxial. Um verdadeiro contraexemplo é $\phi = x^4$: suas tensões variam linearmente e satisfazem o equilíbrio, porém $\nabla^4\phi = 24$, de modo que as deformações resultantes violam a compatibilidade e nenhum campo de deslocamento unívoco as produz em um corpo isotrópico. Um campo de tensão que satisfaz apenas o equilíbrio, portanto, não é necessariamente válido.

## Erro comum

O erro mais comum é esquecer o sinal negativo em $\sigma_{xy} = -\phi_{xy}$ e reportar o sinal errado da tensão de cisalhamento. Outro erro é aplicar o módulo no plano de tensão plana em um problema de deformação plana, subestimando a rigidez por $1/(1-\nu^2)$. Por fim, usar a equação biharmônica de Airy quando há forças de corpo presentes ou quando as deformações térmicas variam espacialmente exige a equação de compatibilidade completa com termos fonte; a equação biharmônica homogênea não é válida nesses casos.

## Conceitos relacionados

Esta aula se baseia nas condições de compatibilidade de deformação de Saint-Venant e nos parâmetros de Lamé, no módulo de Young e no coeficiente de Poisson. Ela fornece a base para a torção de Saint-Venant, a concentração de tensão elástica e as soluções de elasticidade bidimensional.
